package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"service-center-go/internal/models"
)

type PartRepository struct {
	db *sql.DB
}

func NewPartRepository(db *sql.DB) *PartRepository {
	return &PartRepository{db: db}
}

func (r *PartRepository) GetAllParts() ([]models.SparePartView, error) {
	query := `
		SELECT sp.id, sp.article, sp.name, sp.stock_quantity, sp.purchase_price, sp.retail_price,
		       sp.supplier_id, s.name AS supplier_name
		FROM spare_parts sp
		JOIN suppliers s ON sp.supplier_id = s.id
		ORDER BY sp.name ASC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения запчастей: %w", err)
	}
	defer rows.Close()

	var parts []models.SparePartView
	for rows.Next() {
		var p models.SparePartView
		err := rows.Scan(
			&p.ID, &p.Article, &p.Name, &p.StockQuantity,
			&p.PurchasePrice, &p.RetailPrice,
			&p.SupplierID, &p.SupplierName,
		)
		if err != nil {
			return nil, err
		}
		parts = append(parts, p)
	}
	return parts, rows.Err()
}

func (r *PartRepository) CreatePart(dto models.SparePartInputDTO) error {
	if strings.TrimSpace(dto.Article) == "" || strings.TrimSpace(dto.Name) == "" {
		return errors.New("артикул и наименование запчасти обязательны")
	}
	if dto.StockQuantity < 0 || dto.PurchasePrice < 0 || dto.RetailPrice < 0 {
		return errors.New("остаток и цены не могут быть отрицательными")
	}

	query := `
		INSERT INTO spare_parts (article, name, stock_quantity, purchase_price, retail_price, supplier_id)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(query, dto.Article, dto.Name, dto.StockQuantity, dto.PurchasePrice, dto.RetailPrice, dto.SupplierID)
	if err != nil {
		return fmt.Errorf("ошибка добавления детали: %w", err)
	}
	return nil
}

func (r *PartRepository) DeletePart(id int) error {
	_, err := r.db.Exec(`DELETE FROM spare_parts WHERE id = $1`, id)
	if err != nil {
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "violates") {
			return errors.New("нельзя удалить деталь: она уже привязана к выполненным заказам")
		}
		return fmt.Errorf("ошибка удаления детали: %w", err)
	}
	return nil
}

func (r *PartRepository) GetSuppliersLookup() ([]models.LookupItem, error) {
	rows, err := r.db.Query(`SELECT id, name FROM suppliers ORDER BY name`)
	return scanLookup(rows, err)
}
