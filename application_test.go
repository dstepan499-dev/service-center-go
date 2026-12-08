package main

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"service-center-go/internal/config"
	"service-center-go/internal/models"
	"service-center-go/internal/repository"
	"testing"
	"time"
)

func TestValidatePartNumbers(t *testing.T) {
	part := models.SparePartInputDTO{Article: "TEST-1", Name: "Деталь", SupplierID: 1, RetailPrice: 99.99}
	if err := validatePart(part); err != nil {
		t.Fatal(err)
	}
	cases := []models.SparePartInputDTO{
		{Article: part.Article, Name: part.Name, SupplierID: 1, StockQuantity: -1},
		{Article: part.Article, Name: part.Name, SupplierID: 1, PurchasePrice: 0.001},
		{Article: part.Article, Name: part.Name, SupplierID: 1, RetailPrice: 100000000},
		{Article: part.Article, Name: part.Name, SupplierID: 1, RetailPrice: math.Inf(1)},
	}
	for _, invalid := range cases {
		if err := validatePart(invalid); err == nil {
			t.Errorf("invalid part accepted: %+v", invalid)
		}
	}
}

func TestUnauthenticatedAccess(t *testing.T) {
	a := NewApp()
	if _, e := a.GetOrders(); e == nil {
		t.Fatal("orders accessible without login")
	}
	if _, e := a.GetSpareParts(); e == nil {
		t.Fatal("parts accessible without login")
	}
	if _, e := a.ExecuteSQL("SELECT 1"); e == nil {
		t.Fatal("SQL accessible without login")
	}
	if a.CreateOrder(models.OrderInputDTO{}).Success {
		t.Fatal("create allowed without login")
	}
	if a.ChangePassword("old", "new123").Success {
		t.Fatal("password change allowed without login")
	}
}

func TestIntegration(t *testing.T) {
	if os.Getenv("SERVICE_CENTER_INTEGRATION") != "1" {
		t.Skip("local database integration disabled")
	}
	a := NewApp()
	a.startup(context.Background())
	defer a.shutdown(context.Background())
	if a.db == nil {
		t.Fatal("database unavailable")
	}
	accounts := []struct{ login, password string }{{"director", "director123"}, {"manager", "manager123"}, {"master", "master123"}, {"warehouse", "wh123"}, {"admin", "admin123"}}
	for _, account := range accounts {
		t.Run(account.login, func(t *testing.T) {
			r := a.Login(account.login, account.password)
			if !r.Success {
				t.Fatal(r.Message)
			}
			if account.login == "warehouse" {
				if _, e := a.GetOrders(); e == nil {
					t.Fatal("warehouse can access orders")
				}
				if _, e := a.GetDirectory("suppliers"); e != nil {
					t.Fatal(e)
				}
			} else {
				orders, e := a.GetOrders()
				if e != nil {
					t.Fatal(e)
				}
				if account.login == "master" {
					for _, o := range orders {
						if r.User.EmployeeID == nil || o.MasterID != *r.User.EmployeeID {
							t.Fatal("other technician order exposed")
						}
					}
				}
			}
			if account.login == "manager" || account.login == "master" || account.login == "warehouse" {
				if _, e := a.ExecuteSQL("SELECT 1"); e == nil {
					t.Fatal("report access not restricted")
				}
			}
		})
	}
	if r := a.Login("admin", "admin123"); !r.Success {
		t.Fatal(r.Message)
	}
	if _, e := a.GetAnalytics("2020-01-01", "2030-12-31"); e != nil {
		t.Fatal(e)
	}
	if r, e := a.ExecuteSQL("SELECT count(*) AS total FROM orders"); e != nil || len(r.Rows) != 1 {
		t.Fatalf("report failed: %v", e)
	}
	if _, e := a.ExecuteSQL("SELECT password_hash FROM app_users"); e == nil {
		t.Fatal("password hashes exposed")
	}
	if _, e := a.ExecuteSQL("SELECT FROM invalid syntax"); e == nil {
		t.Fatal("invalid SQL accepted")
	}
	if _, e := a.ExecuteSQL("SELECT 1; SELECT 2"); e == nil {
		t.Fatal("multiple statements accepted")
	}
	for _, q := range []string{"SELECT set_config('role','postgres',false)", "SELECT set_config('session_authorization','postgres',false)", "SELECT set_config('default_transaction_read_only','off',false)"} {
		_, _ = a.ExecuteSQL(q)
	}
	if _, e := a.ExecuteSQL("SELECT password_hash FROM app_users"); e == nil {
		t.Fatal("privilege escalation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	d := models.OrderInputDTO{OrderNumber: fmt.Sprintf("ORD-%d", time.Now().UnixNano()), ClientType: "individual", AcceptanceDate: time.Now().Format("2006-01-02"), WarrantyMonths: 6, TotalCost: 0, Status: "diagnostics", Quality: "success"}
	if e := a.db.QueryRow(`SELECT (SELECT min(id) FROM items),(SELECT min(id) FROM individuals),(SELECT e.id FROM employees e JOIN positions p ON p.id=e.position_id WHERE p.name ILIKE '%мастер%' AND e.status='active' LIMIT 1)`).Scan(&d.ItemID, &d.ClientID, &d.MasterID); e != nil {
		t.Fatal(e)
	}
	repo := repository.NewOrderRepository(a.db)
	if e := repo.SaveOrder(ctx, d, nil); e != nil {
		t.Fatal(e)
	}
	var id int
	if e := a.db.QueryRow(`SELECT id FROM orders WHERE order_number=$1`, d.OrderNumber).Scan(&id); e != nil {
		t.Fatal(e)
	}
	defer a.db.Exec(`DELETE FROM orders WHERE id=$1`, id)
	d.ID = id
	d.Status = "repair"
	if e := repo.SaveOrder(ctx, d, nil); e != nil {
		t.Fatal(e)
	}
	if e := repo.DeleteSafe(ctx, id); e != nil {
		t.Fatal(e)
	}
	db, e := sql.Open("pgx", func() string {
		cfg := config.LoadConfig()
		cfg.DBUser = "service_center_report"
		cfg.DBPassword = "service_center_local_reports_2026"
		return cfg.DSN()
	}())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var super bool
	if e = db.QueryRow(`SELECT rolsuper FROM pg_roles WHERE rolname=current_user`).Scan(&super); e != nil || super {
		t.Fatalf("unsafe report login: %v", e)
	}
}
