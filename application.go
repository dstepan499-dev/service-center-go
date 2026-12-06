package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"service-center-go/internal/config"
	"service-center-go/internal/database"
	"service-center-go/internal/models"
	"service-center-go/internal/repository"
)

type App struct {
	ctx         context.Context
	db          *sql.DB
	reportDB    *sql.DB
	userRepo    *repository.UserRepository
	orderRepo   *repository.OrderRepository
	partRepo    *repository.PartRepository
	mu          sync.RWMutex
	currentUser *models.User
}
type ActionResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func NewApp() *App { return &App{} }
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := config.LoadEnv(); err != nil {
		log.Printf("Настройки: %v", err)
		return
	}
	cfg := config.LoadConfig()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Printf("PostgreSQL: %v", err)
		return
	}
	a.db = db
	a.userRepo = repository.NewUserRepository(db)
	a.orderRepo = repository.NewOrderRepository(db)
	a.partRepo = repository.NewPartRepository(db)
	pc, err := pgx.ParseConfig(cfg.DSN())
	if err != nil {
		log.Print(err)
		return
	}
	// A separate login is the security boundary: SET ROLE/RESET ROLE cannot
	// restore the application's privileged connection identity.
	pc.User = "fixflow_report"
	pc.Password = os.Getenv("REPORT_DB_PASSWORD")
	if pc.Password == "" {
		pc.Password = "fixflow_local_reports_2026"
	}
	pc.DefaultQueryExecMode = pgx.QueryExecModeExec
	pc.RuntimeParams["default_transaction_read_only"] = "on"
	pc.RuntimeParams["statement_timeout"] = "5000"
	pc.RuntimeParams["lock_timeout"] = "1000"
	a.reportDB = stdlib.OpenDB(*pc)
	a.reportDB.SetMaxOpenConns(2)
	log.Print("PostgreSQL подключён")
}
func (a *App) shutdown(ctx context.Context) {
	if a.reportDB != nil {
		a.reportDB.Close()
	}
	if a.db != nil {
		a.db.Close()
	}
}
func (a *App) user() *models.User {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.currentUser == nil {
		return nil
	}
	u := *a.currentUser
	return &u
}
func (a *App) allowed(roles ...string) (*models.User, error) {
	u := a.user()
	if u == nil {
		return nil, errors.New("войдите в систему")
	}
	if a.db == nil {
		return nil, errors.New("нет подключения к базе данных")
	}
	for _, r := range roles {
		if u.Role == r {
			return u, nil
		}
	}
	return nil, errors.New("недостаточно прав для этой операции")
}
func (a *App) queryContext() (context.Context, context.CancelFunc) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, 8*time.Second)
}
func result(err error, msg string) ActionResult {
	if err != nil {
		log.Print(err)
		return ActionResult{false, err.Error()}
	}
	return ActionResult{true, msg}
}
func (a *App) Login(username, password string) models.AuthResponse {
	a.mu.Lock()
	a.currentUser = nil
	a.mu.Unlock()
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return models.AuthResponse{Message: "Заполните поля логина и пароля"}
	}
	if a.userRepo == nil {
		return models.AuthResponse{Message: "Нет подключения к базе данных. Проверьте PostgreSQL и перезапустите приложение."}
	}
	u, err := a.userRepo.Authenticate(username, password)
	if err != nil {
		return models.AuthResponse{Message: err.Error()}
	}
	a.mu.Lock()
	a.currentUser = u
	a.mu.Unlock()
	return models.AuthResponse{Success: true, Message: "Добро пожаловать!", User: u}
}
func (a *App) Logout() bool                 { a.mu.Lock(); a.currentUser = nil; a.mu.Unlock(); return true }
func (a *App) GetCurrentUser() *models.User { return a.user() }
func (a *App) ChangePassword(old, next string) ActionResult {
	u, e := a.allowed("director", "admin", "manager", "master", "warehouse")
	if e != nil {
		return result(e, "")
	}
	return result(a.userRepo.ChangePassword(u.ID, old, next), "Пароль изменён")
}
func (a *App) GetOrders() ([]models.OrderView, error) {
	u, e := a.allowed("director", "admin", "manager", "master")
	if e != nil {
		return nil, e
	}
	var master *int
	if u.Role == "master" {
		if u.EmployeeID == nil {
			return nil, errors.New("учётная запись не привязана к мастеру")
		}
		master = u.EmployeeID
	}
	ctx, cancel := a.queryContext()
	defer cancel()
	return a.orderRepo.GetAllOrders(ctx, master)
}
func (a *App) orderAccess(id int) (*models.User, error) {
	u, e := a.allowed("director", "admin", "manager", "master")
	if e != nil {
		return nil, e
	}
	if u.Role == "master" {
		if u.EmployeeID == nil {
			return nil, errors.New("учётная запись не привязана к мастеру")
		}
		var assigned int
		ctx, cancel := a.queryContext()
		defer cancel()
		if e = a.db.QueryRowContext(ctx, `SELECT master_id FROM orders WHERE id=$1`, id).Scan(&assigned); e != nil {
			return nil, e
		}
		if assigned != *u.EmployeeID {
			return nil, errors.New("нет доступа к этому заказу")
		}
	}
	return u, nil
}
func (a *App) CreateOrder(d models.OrderInputDTO) ActionResult {
	_, e := a.allowed("director", "admin", "manager")
	if e != nil {
		return result(e, "")
	}
	d.ID = 0
	ctx, c := a.queryContext()
	defer c()
	return result(a.orderRepo.SaveOrder(ctx, d, nil), "Заказ создан")
}
func (a *App) UpdateOrder(d models.OrderInputDTO) ActionResult {
	u, e := a.orderAccess(d.ID)
	if e != nil {
		return result(e, "")
	}
	var master *int
	if u.Role == "master" {
		master = u.EmployeeID
	}
	ctx, c := a.queryContext()
	defer c()
	return result(a.orderRepo.SaveOrder(ctx, d, master), "Заказ сохранён")
}
func (a *App) DeleteOrder(id int) ActionResult {
	_, e := a.allowed("director", "admin")
	if e != nil {
		return result(e, "")
	}
	ctx, c := a.queryContext()
	defer c()
	return result(a.orderRepo.DeleteSafe(ctx, id), "Заказ удалён")
}
func (a *App) GetOrderComposition(id int) (*models.OrderDetail, error) {
	if _, e := a.orderAccess(id); e != nil {
		return nil, e
	}
	return a.orderRepo.GetOrderComposition(id)
}
func (a *App) GetItemsLookup() ([]models.LookupItem, error) {
	if _, e := a.allowed("director", "admin", "manager", "master"); e != nil {
		return nil, e
	}
	return a.orderRepo.GetItemsLookup()
}
func (a *App) GetClientsLookup() ([]models.LookupItem, error) {
	if _, e := a.allowed("director", "admin", "manager", "master"); e != nil {
		return nil, e
	}
	ctx, c := a.queryContext()
	defer c()
	rows, e := a.db.QueryContext(ctx, `SELECT id,concat_ws(' ',surname,first_name,patronymic)||' · '||phone,'individual' FROM individuals UNION ALL SELECT id,name||' · '||phone,'legal' FROM legal_entities ORDER BY 2`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []models.LookupItem{}
	for rows.Next() {
		var v models.LookupItem
		if e = rows.Scan(&v.ID, &v.Name, &v.Type); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (a *App) GetMastersLookup() ([]models.LookupItem, error) {
	if _, e := a.allowed("director", "admin", "manager", "master"); e != nil {
		return nil, e
	}
	return a.orderRepo.GetMastersLookup()
}
func (a *App) GetFaultsLookup() ([]models.LookupItem, error) {
	if _, e := a.allowed("director", "admin", "manager", "master"); e != nil {
		return nil, e
	}
	return a.orderRepo.GetFaultsLookup()
}
func (a *App) GetPartsLookup() ([]models.LookupItem, error) {
	if _, e := a.allowed("director", "admin", "manager", "master"); e != nil {
		return nil, e
	}
	return a.orderRepo.GetPartsLookup()
}
func (a *App) GetSpareParts() ([]models.SparePartView, error) {
	if _, e := a.allowed("director", "admin", "warehouse", "master"); e != nil {
		return nil, e
	}
	return a.partRepo.GetAllParts()
}
func validatePart(d models.SparePartInputDTO) error {
	if strings.TrimSpace(d.Article) == "" || len(d.Article) > 50 || strings.TrimSpace(d.Name) == "" || len([]rune(d.Name)) > 150 || d.SupplierID <= 0 {
		return errors.New("заполните артикул, название и поставщика")
	}
	if d.StockQuantity < 0 || d.PurchasePrice < 0 || d.RetailPrice < 0 || math.IsNaN(d.PurchasePrice) || math.IsNaN(d.RetailPrice) || math.IsInf(d.PurchasePrice, 0) || math.IsInf(d.RetailPrice, 0) {
		return errors.New("цены и остаток должны быть неотрицательными числами")
	}
	return nil
}
func (a *App) CreateSparePart(d models.SparePartInputDTO) ActionResult {
	if _, e := a.allowed("director", "admin", "warehouse"); e != nil {
		return result(e, "")
	}
	if e := validatePart(d); e != nil {
		return result(e, "")
	}
	return result(a.partRepo.CreatePart(d), "Деталь добавлена")
}
func (a *App) UpdateSparePart(d models.SparePartInputDTO) ActionResult {
	if _, e := a.allowed("director", "admin", "warehouse"); e != nil {
		return result(e, "")
	}
	if e := validatePart(d); e != nil {
		return result(e, "")
	}
	ctx, c := a.queryContext()
	defer c()
	r, e := a.db.ExecContext(ctx, `UPDATE spare_parts SET article=$1,name=$2,stock_quantity=$3,purchase_price=$4,retail_price=$5,supplier_id=$6 WHERE id=$7`, d.Article, d.Name, d.StockQuantity, d.PurchasePrice, d.RetailPrice, d.SupplierID, d.ID)
	if e == nil {
		n, err := r.RowsAffected()
		e = err
		if n == 0 {
			e = errors.New("деталь не найдена")
		}
	}
	return result(e, "Деталь сохранена")
}
func (a *App) DeleteSparePart(id int) ActionResult {
	if _, e := a.allowed("director", "admin", "warehouse"); e != nil {
		return result(e, "")
	}
	return result(a.partRepo.DeletePart(id), "Деталь удалена")
}
func (a *App) GetSuppliersLookup() ([]models.LookupItem, error) {
	if _, e := a.allowed("director", "admin", "warehouse"); e != nil {
		return nil, e
	}
	return a.partRepo.GetSuppliersLookup()
}
func (a *App) allowDirectory(name string) error {
	switch name {
	case "clients", "individual", "legal", "items":
		_, err := a.allowed("director", "admin", "manager")
		return err
	case "suppliers":
		_, err := a.allowed("director", "admin", "warehouse")
		return err
	default:
		return errors.New("неизвестный справочник")
	}
}

func (a *App) GetDirectory(name string) (repository.DirectoryTable, error) {
	if err := a.allowDirectory(name); err != nil {
		return repository.DirectoryTable{}, err
	}
	ctx, cancel := a.queryContext()
	defer cancel()
	return repository.ReadDirectory(ctx, a.db, name)
}

func (a *App) GetDirectoryLookups(name string) (map[string][]models.LookupItem, error) {
	if err := a.allowDirectory(name); err != nil {
		return nil, err
	}
	ctx, cancel := a.queryContext()
	defer cancel()
	return repository.DirectoryLookups(ctx, a.db, name)
}

func (a *App) GetDirectoryRecord(kind string, id int) (models.DirectoryRecord, error) {
	if err := a.allowDirectory(kind); err != nil {
		return models.DirectoryRecord{}, err
	}
	ctx, cancel := a.queryContext()
	defer cancel()
	return repository.ReadDirectoryRecord(ctx, a.db, kind, id)
}

func (a *App) SaveDirectoryRecord(record models.DirectoryRecord) ActionResult {
	if err := a.allowDirectory(record.Kind); err != nil {
		return result(err, "")
	}
	ctx, cancel := a.queryContext()
	defer cancel()
	return result(repository.SaveDirectoryRecord(ctx, a.db, record), "Запись сохранена")
}

func (a *App) DeleteDirectoryRecord(kind string, id int) ActionResult {
	if err := a.allowDirectory(kind); err != nil {
		return result(err, "")
	}
	ctx, cancel := a.queryContext()
	defer cancel()
	return result(repository.DeleteDirectoryRecord(ctx, a.db, kind, id), "Запись удалена")
}
func (a *App) ExecuteSQL(q string) (repository.TableResult, error) {
	if _, e := a.allowed("director", "admin"); e != nil {
		return repository.TableResult{}, e
	}
	if a.reportDB == nil {
		return repository.TableResult{}, errors.New("отчётное соединение недоступно")
	}
	ctx, c := a.queryContext()
	defer c()
	return repository.RunReport(ctx, a.reportDB, q)
}
func (a *App) GetAnalytics(from, to string) (repository.Dashboard, error) {
	if _, e := a.allowed("director", "admin"); e != nil {
		return repository.Dashboard{}, e
	}
	ctx, c := a.queryContext()
	defer c()
	return repository.Analytics(ctx, a.db, from, to)
}
func (a *App) ExportCSV(t repository.TableResult) ActionResult {
	if _, e := a.allowed("director", "admin"); e != nil {
		return result(e, "")
	}
	if len(t.Rows) > 1000 || len(t.Columns) > 200 {
		return result(errors.New("слишком большой отчёт"), "")
	}
	path, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: "report.csv", Filters: []runtime.FileFilter{{DisplayName: "CSV", Pattern: "*.csv"}}})
	if e != nil || path == "" {
		return result(e, "Сохранение отменено")
	}
	var b strings.Builder
	b.WriteString("\ufeff")
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.Write(t.Columns)
	for _, row := range t.Rows {
		cells := make([]string, len(row))
		for i, v := range row {
			if v != nil {
				cells[i] = fmt.Sprint(v)
			}
			if strings.HasPrefix(cells[i], "=") || strings.HasPrefix(cells[i], "+") || strings.HasPrefix(cells[i], "-") || strings.HasPrefix(cells[i], "@") || strings.HasPrefix(cells[i], "\t") {
				cells[i] = "'" + cells[i]
			}
		}
		if e = w.Write(cells); e != nil {
			return result(e, "")
		}
	}
	w.Flush()
	if e = w.Error(); e != nil {
		return result(e, "")
	}
	return result(os.WriteFile(path, []byte(b.String()), 0600), "CSV сохранён")
}
func (a *App) ExportChart(data string) ActionResult {
	if _, e := a.allowed("director", "admin"); e != nil {
		return result(e, "")
	}
	if len(data) > 20*1024*1024 || !strings.HasPrefix(data, "data:image/png;base64,") {
		return result(errors.New("неверное изображение"), "")
	}
	raw, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, "data:image/png;base64,"))
	if e != nil {
		return result(e, "")
	}
	if len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		return result(errors.New("неверный PNG"), "")
	}
	path, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: "chart.png", Filters: []runtime.FileFilter{{DisplayName: "PNG", Pattern: "*.png"}}})
	if e != nil || path == "" {
		return result(e, "Сохранение отменено")
	}
	return result(os.WriteFile(path, raw, 0600), "График сохранён")
}
