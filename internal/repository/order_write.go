package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"service-center-go/internal/models"
	"sort"
	"strings"
	"time"
)

var orderNumberPattern = regexp.MustCompile(`^ORD-[0-9]+(-[0-9]+)?$`)

func ValidMoney(value, maximum float64) bool {
	return value >= 0 && value <= maximum && math.Round(value*100)/100 == value
}

func ValidateOrder(d models.OrderInputDTO) error {
	return validateOrder(d, "")
}

func validateOrder(d models.OrderInputDTO, existingNumber string) error {
	number := strings.TrimSpace(d.OrderNumber)
	if number == "" || len(number) > 30 || (number != existingNumber && !orderNumberPattern.MatchString(number)) {
		return errors.New("введите номер заказа в формате ORD-123 или ORD-2026-001, до 30 символов")
	}
	if d.ItemID <= 0 || d.ClientID <= 0 || d.MasterID <= 0 {
		return errors.New("заполните номер заказа, технику, клиента и мастера")
	}
	today := time.Now().Format(time.DateOnly)
	date, err := time.Parse(time.DateOnly, d.AcceptanceDate)
	if err != nil || date.Year() < 1 || d.AcceptanceDate > today {
		return errors.New("некорректная дата приёма")
	}
	if d.IssueDate != nil && *d.IssueDate != "" {
		if d.Status != "issued" {
			return errors.New("дата выдачи указывается только для заказа со статусом «Выдан»")
		}
		issued, e := time.Parse(time.DateOnly, *d.IssueDate)
		if e != nil || *d.IssueDate > today {
			return errors.New("укажите корректную дату выдачи не позднее сегодняшней")
		}
		if issued.Before(date) {
			return errors.New("дата выдачи не может быть раньше даты приёма")
		}
	}
	if d.ClientType != "individual" && d.ClientType != "legal" {
		return errors.New("неверный тип клиента")
	}
	if d.WarrantyMonths <= 0 || d.WarrantyMonths > 120 || !ValidMoney(d.TotalCost, 9999999999.99) {
		return errors.New("проверьте стоимость и гарантию (1–120 месяцев)")
	}
	switch d.Status {
	case "diagnostics", "repair", "ready", "issued":
	default:
		return errors.New("неверный статус")
	}
	if d.Quality != "success" && d.Quality != "warranty_defect" {
		return errors.New("неверная оценка качества")
	}
	seen := map[int]bool{}
	for _, f := range d.FaultIDs {
		if f <= 0 || seen[f] {
			return errors.New("некорректный список дефектов")
		}
		seen[f] = true
	}
	seen = map[int]bool{}
	for _, p := range d.Parts {
		if p.PartID <= 0 || p.Quantity <= 0 || p.Quantity > math.MaxInt32 || seen[p.PartID] {
			return errors.New("проверьте количество и список деталей")
		}
		seen[p.PartID] = true
	}
	return nil
}

func (r *OrderRepository) SaveOrder(ctx context.Context, d models.OrderInputDTO, master *int) error {
	d.OrderNumber = strings.TrimSpace(d.OrderNumber)
	if d.ID <= 0 {
		if master != nil {
			return errors.New("мастер не может создавать заказ")
		}
		if err := ValidateOrder(d); err != nil {
			return err
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM employees e JOIN positions p ON p.id=e.position_id WHERE e.id=$1 AND e.status='active' AND p.name ILIKE '%мастер%')`, d.MasterID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errors.New("выберите действующего мастера")
	}
	if d.ID > 0 {
		var status, existingNumber string
		var assigned int
		if err = tx.QueryRowContext(ctx, `SELECT status,master_id,order_number FROM orders WHERE id=$1 FOR UPDATE`, d.ID).Scan(&status, &assigned, &existingNumber); err != nil {
			return err
		}
		if master != nil && (assigned != *master || d.MasterID != assigned) {
			return errors.New("нет доступа к этому заказу")
		}
		if status == "issued" {
			return errors.New("выданный заказ доступен только для просмотра")
		}
		if master != nil {
			if d.Status == "issued" {
				return errors.New("выдача заказа доступна менеджеру")
			}
			if err = tx.QueryRowContext(ctx, `SELECT order_number,item_id,client_type,client_id,acceptance_date::text,warranty_months,total_cost FROM orders WHERE id=$1`, d.ID).Scan(&d.OrderNumber, &d.ItemID, &d.ClientType, &d.ClientID, &d.AcceptanceDate, &d.WarrantyMonths, &d.TotalCost); err != nil {
				return err
			}
		}
		if err := validateOrder(d, existingNumber); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM order_faults WHERE order_id=$1`, d.ID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM order_parts WHERE order_id=$1`, d.ID)
		if err != nil {
			return err
		}
	}
	if err := lockClient(ctx, tx, d.ClientType, d.ClientID, false); err != nil {
		return err
	}
	if d.ID <= 0 {
		err = tx.QueryRowContext(ctx, `INSERT INTO orders(order_number,item_id,client_type,client_id,master_id,acceptance_date,warranty_months,total_cost,status,quality) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'diagnostics',$9) RETURNING id`, d.OrderNumber, d.ItemID, d.ClientType, d.ClientID, d.MasterID, d.AcceptanceDate, d.WarrantyMonths, d.TotalCost, d.Quality).Scan(&d.ID)
		if err != nil {
			return err
		}
	}
	for _, f := range d.FaultIDs {
		if _, err = tx.ExecContext(ctx, `INSERT INTO order_faults(order_id,fault_id) VALUES($1,$2)`, d.ID, f); err != nil {
			return err
		}
	}
	sort.Slice(d.Parts, func(i, j int) bool { return d.Parts[i].PartID < d.Parts[j].PartID })
	for _, p := range d.Parts {
		var stock int
		if err = tx.QueryRowContext(ctx, `SELECT stock_quantity FROM spare_parts WHERE id=$1 FOR UPDATE`, p.PartID).Scan(&stock); err != nil {
			return err
		}
		if stock < p.Quantity {
			return fmt.Errorf("недостаточно детали №%d: доступно %d", p.PartID, stock)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO order_parts(order_id,part_id,quantity) VALUES($1,$2,$3)`, d.ID, p.PartID, p.Quantity); err != nil {
			return err
		}
	}
	var issue interface{}
	if d.IssueDate != nil && *d.IssueDate != "" {
		issue = *d.IssueDate
	} else if d.Status == "issued" {
		issue = time.Now().Format(time.DateOnly)
	}
	_, err = tx.ExecContext(ctx, `UPDATE orders SET order_number=$1,item_id=$2,client_type=$3,client_id=$4,master_id=$5,acceptance_date=$6,warranty_months=$7,total_cost=$8,status=$9,quality=$10,issue_date=$11 WHERE id=$12`, d.OrderNumber, d.ItemID, d.ClientType, d.ClientID, d.MasterID, d.AcceptanceDate, d.WarrantyMonths, d.TotalCost, d.Status, d.Quality, issue, d.ID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *OrderRepository) DeleteSafe(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM orders WHERE id=$1 AND status <> 'issued'`, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("заказ не найден или уже выдан; удаление запрещено")
	}
	return nil
}
