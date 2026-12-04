package models

// OrderView - отображение заказа с замененными FK на читаемые строки
type OrderView struct {
	ID             int     `json:"id"`
	OrderNumber    string  `json:"orderNumber"`
	ItemID         int     `json:"itemId"`
	ItemName       string  `json:"itemName"`   // Тип + Бренд + Серийный номер
	ClientType     string  `json:"clientType"` // individual / legal
	ClientID       int     `json:"clientId"`
	ClientName     string  `json:"clientName"` // ФИО или название компании
	MasterID       int     `json:"masterId"`
	MasterName     string  `json:"masterName"`     // ФИО мастера
	AcceptanceDate string  `json:"acceptanceDate"` // YYYY-MM-DD
	IssueDate      *string `json:"issueDate"`      // YYYY-MM-DD
	WarrantyMonths int     `json:"warrantyMonths"`
	TotalCost      float64 `json:"totalCost"`
	Status         string  `json:"status"`  // diagnostics, repair, ready, issued
	Quality        string  `json:"quality"` // success, warranty_defect
}

// OrderInputDTO - данные формы добавления/редактирования заказа
type OrderInputDTO struct {
	ID             int              `json:"id"`
	OrderNumber    string           `json:"orderNumber"`
	ItemID         int              `json:"itemId"`
	ClientType     string           `json:"clientType"`
	ClientID       int              `json:"clientId"`
	MasterID       int              `json:"masterId"`
	AcceptanceDate string           `json:"acceptanceDate"`
	IssueDate      *string          `json:"issueDate"`
	WarrantyMonths int              `json:"warrantyMonths"`
	TotalCost      float64          `json:"totalCost"`
	Status         string           `json:"status"`
	Quality        string           `json:"quality"`
	FaultIDs       []int            `json:"faultIds"` // Для связующей таблицы order_faults
	PartID         *int             `json:"partId"`   // Для связующей таблицы order_parts
	PartQuantity   int              `json:"partQuantity"`
	Parts          []OrderPartInput `json:"parts"`
}

// LookupItem - вспомогательная структура для выпадающих списков <select>
type LookupItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

// OrderDetail - детальный состав заказа (выявленные дефекты и запчасти)
type OrderDetail struct {
	Faults    []string         `json:"faults"`
	Parts     []string         `json:"parts"`
	FaultIDs  []int            `json:"faultIds"`
	PartItems []OrderPartInput `json:"partItems"`
}

type OrderPartInput struct {
	PartID   int `json:"partId"`
	Quantity int `json:"quantity"`
}
