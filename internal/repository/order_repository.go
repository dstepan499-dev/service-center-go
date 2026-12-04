package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"service-center-go/internal/models"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// GetAllOrders возвращает заказы с подстановкой строковых названий вместо ID (JOIN)
func (r *OrderRepository) GetAllOrders(ctx context.Context, master *int) ([]models.OrderView, error) {
	query := `
		SELECT
			o.id, o.order_number, o.item_id,
			it.name || ' ' || b.name || ' (' || i.serial_number || ')' AS item_name,
			o.client_type, o.client_id,
			CASE
				WHEN o.client_type = 'individual' THEN ind.surname || ' ' || ind.first_name || ' (' || ind.phone || ')'
				ELSE leg.name || ' (' || leg.phone || ')'
			END AS client_name,
			o.master_id,
			emp.surname || ' ' || LEFT(emp.first_name, 1) || '.' AS master_name,
			TO_CHAR(o.acceptance_date, 'YYYY-MM-DD') AS acceptance_date,
			TO_CHAR(o.issue_date, 'YYYY-MM-DD') AS issue_date,
			o.warranty_months, o.total_cost, o.status, o.quality
		FROM orders o
		JOIN items i ON o.item_id = i.id
		JOIN item_types it ON i.item_type_id = it.id
		JOIN brands b ON i.brand_id = b.id
		LEFT JOIN individuals ind ON o.client_type = 'individual' AND o.client_id = ind.id
		LEFT JOIN legal_entities leg ON o.client_type = 'legal' AND o.client_id = leg.id
		JOIN employees emp ON o.master_id = emp.id
		WHERE ($1::integer IS NULL OR o.master_id=$1)
		ORDER BY o.id DESC
	`

	rows, err := r.db.QueryContext(ctx, query, master)
	if err != nil {
		return nil, fmt.Errorf("ошибка выборки заказов: %w", err)
	}
	defer rows.Close()

	var orders []models.OrderView
	for rows.Next() {
		var o models.OrderView
		var issueDate sql.NullString

		err := rows.Scan(
			&o.ID, &o.OrderNumber, &o.ItemID, &o.ItemName,
			&o.ClientType, &o.ClientID, &o.ClientName,
			&o.MasterID, &o.MasterName,
			&o.AcceptanceDate, &issueDate,
			&o.WarrantyMonths, &o.TotalCost, &o.Status, &o.Quality,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования заказа: %w", err)
		}

		if issueDate.Valid {
			s := issueDate.String
			o.IssueDate = &s
		}
		orders = append(orders, o)
	}

	return orders, rows.Err()
}

// CreateOrder создает заказ и связывает его с дефектами и запчастями в единой транзакции (TCL)
func (r *OrderRepository) CreateOrder(dto models.OrderInputDTO) error {
	if strings.TrimSpace(dto.OrderNumber) == "" {
		return errors.New("номер заказа обязателен для заполнения")
	}
	if dto.TotalCost < 0 {
		return errors.New("стоимость заказа не может быть отрицательной")
	}

	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Вставка в таблицу orders
	orderQuery := `
		INSERT INTO orders (order_number, item_id, client_type, client_id, master_id, acceptance_date, warranty_months, total_cost, status, quality)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`
	var newOrderID int
	err = tx.QueryRowContext(ctx, orderQuery,
		dto.OrderNumber, dto.ItemID, dto.ClientType, dto.ClientID, dto.MasterID,
		dto.AcceptanceDate, dto.WarrantyMonths, dto.TotalCost, dto.Status, dto.Quality,
	).Scan(&newOrderID)
	if err != nil {
		return fmt.Errorf("ошибка вставки заказа: %w", err)
	}

	// 2. Вставка в промежуточную таблицу order_faults
	for _, fID := range dto.FaultIDs {
		if fID > 0 {
			_, err = tx.ExecContext(ctx, `INSERT INTO order_faults (order_id, fault_id) VALUES ($1, $2)`, newOrderID, fID)
			if err != nil {
				return fmt.Errorf("ошибка привязки неисправности: %w", err)
			}
		}
	}

	// 3. Вставка в промежуточную таблицу order_parts
	if dto.PartID != nil && *dto.PartID > 0 && dto.PartQuantity > 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO order_parts (order_id, part_id, quantity) VALUES ($1, $2, $3)`,
			newOrderID, *dto.PartID, dto.PartQuantity)
		if err != nil {
			return fmt.Errorf("ошибка привязки запчасти: %w", err)
		}
	}

	return tx.Commit()
}

// UpdateOrder обновляет существующий заказ
func (r *OrderRepository) UpdateOrder(dto models.OrderInputDTO) error {
	query := `
		UPDATE orders
		SET master_id = $1, total_cost = $2, status = $3, quality = $4,
		    issue_date = CASE WHEN $5 = '' THEN NULL ELSE $5::DATE END,
		    warranty_months = $6
		WHERE id = $7
	`
	var issueDateStr string
	if dto.IssueDate != nil {
		issueDateStr = *dto.IssueDate
	}

	_, err := r.db.Exec(query, dto.MasterID, dto.TotalCost, dto.Status, dto.Quality, issueDateStr, dto.WarrantyMonths, dto.ID)
	if err != nil {
		return fmt.Errorf("ошибка обновления заказа: %w", err)
	}
	return nil
}

// DeleteOrder удаляет заказ
func (r *OrderRepository) DeleteOrder(id int) error {
	_, err := r.db.Exec(`DELETE FROM orders WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить заказ: %w", err)
	}
	return nil
}

// GetOrderComposition возвращает список неисправностей и запчастей заказа
func (r *OrderRepository) GetOrderComposition(orderID int) (*models.OrderDetail, error) {
	detail := &models.OrderDetail{
		Faults: []string{},
		Parts:  []string{},
	}

	// Дефекты
	fRows, err := r.db.Query(`
		SELECT f.id, f.description || ' (' || f.fixed_cost || ' руб.)'
		FROM order_faults of
		JOIN faults f ON of.fault_id = f.id
		WHERE of.order_id = $1
	`, orderID)
	if err != nil {
		return nil, err
	}
	{
		defer fRows.Close()
		for fRows.Next() {
			var desc string
			var id int
			if err := fRows.Scan(&id, &desc); err != nil {
				return nil, err
			}
			detail.Faults = append(detail.Faults, desc)
			detail.FaultIDs = append(detail.FaultIDs, id)
		}
		if err := fRows.Err(); err != nil {
			return nil, err
		}
		fRows.Close()
	}

	// Запчасти
	pRows, err := r.db.Query(`
		SELECT op.part_id, op.quantity, sp.name || ' x' || op.quantity || ' шт. (' || (sp.retail_price * op.quantity) || ' руб.)'
		FROM order_parts op
		JOIN spare_parts sp ON op.part_id = sp.id
		WHERE op.order_id = $1
	`, orderID)
	if err != nil {
		return nil, err
	}
	{
		defer pRows.Close()
		for pRows.Next() {
			var partStr string
			var p models.OrderPartInput
			if err := pRows.Scan(&p.PartID, &p.Quantity, &partStr); err != nil {
				return nil, err
			}
			detail.Parts = append(detail.Parts, partStr)
			detail.PartItems = append(detail.PartItems, p)
		}
		if err := pRows.Err(); err != nil {
			return nil, err
		}
	}

	return detail, nil
}

// Вспомогательные методы для выпадающих списков (Select в модальном окне)
func (r *OrderRepository) GetItemsLookup() ([]models.LookupItem, error) {
	rows, err := r.db.Query(`
		SELECT i.id, it.name || ' ' || b.name || ' (SN: ' || i.serial_number || ')'
		FROM items i
		JOIN item_types it ON i.item_type_id = it.id
		JOIN brands b ON i.brand_id = b.id
		ORDER BY it.name
	`)
	return scanLookup(rows, err)
}

func (r *OrderRepository) GetClientsLookup() ([]models.LookupItem, error) {
	rows, err := r.db.Query(`
		SELECT id, surname || ' ' || first_name || ' (' || phone || ')'
		FROM individuals
		ORDER BY surname
	`)
	return scanLookup(rows, err)
}

func (r *OrderRepository) GetMastersLookup() ([]models.LookupItem, error) {
	rows, err := r.db.Query(`
		SELECT e.id, e.surname || ' ' || e.first_name || ' (' || q.name || ')'
		FROM employees e
		JOIN qualifications q ON e.qualification_id = q.id
		WHERE e.status = 'active' AND EXISTS (SELECT 1 FROM positions p WHERE p.id=e.position_id AND p.name ILIKE '%мастер%')
		ORDER BY e.surname
	`)
	return scanLookup(rows, err)
}

func (r *OrderRepository) GetFaultsLookup() ([]models.LookupItem, error) {
	rows, err := r.db.Query(`SELECT id, description || ' — ' || fixed_cost || ' руб.' FROM faults ORDER BY description`)
	return scanLookup(rows, err)
}

func (r *OrderRepository) GetPartsLookup() ([]models.LookupItem, error) {
	rows, err := r.db.Query(`
		SELECT id, name || ' [' || article || '] (Остаток: ' || stock_quantity || ' шт., ' || retail_price || ' руб.)'
		FROM spare_parts
		WHERE stock_quantity > 0
		ORDER BY name
	`)
	return scanLookup(rows, err)
}

func scanLookup(rows *sql.Rows, err error) ([]models.LookupItem, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.LookupItem
	for rows.Next() {
		var item models.LookupItem
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}
