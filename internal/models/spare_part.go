package models

// SparePartView - деталь с именем поставщика вместо supplier_id
type SparePartView struct {
	ID            int     `json:"id"`
	Article       string  `json:"article"`
	Name          string  `json:"name"`
	StockQuantity int     `json:"stockQuantity"`
	PurchasePrice float64 `json:"purchasePrice"`
	RetailPrice   float64 `json:"retailPrice"`
	SupplierID    int     `json:"supplierId"`
	SupplierName  string  `json:"supplierName"` // Название компании-поставщика
}

type SparePartInputDTO struct {
	ID            int     `json:"id"`
	Article       string  `json:"article"`
	Name          string  `json:"name"`
	StockQuantity int     `json:"stockQuantity"`
	PurchasePrice float64 `json:"purchasePrice"`
	RetailPrice   float64 `json:"retailPrice"`
	SupplierID    int     `json:"supplierId"`
}
