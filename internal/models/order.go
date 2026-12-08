package models

type OrderView struct {
	ID             int     `json:"id"`
	OrderNumber    string  `json:"orderNumber"`
	ItemID         int     `json:"itemId"`
	ItemName       string  `json:"itemName"`
	ClientType     string  `json:"clientType"`
	ClientID       int     `json:"clientId"`
	ClientName     string  `json:"clientName"`
	MasterID       int     `json:"masterId"`
	MasterName     string  `json:"masterName"`
	AcceptanceDate string  `json:"acceptanceDate"`
	IssueDate      *string `json:"issueDate"`
	WarrantyMonths int     `json:"warrantyMonths"`
	TotalCost      float64 `json:"totalCost"`
	Status         string  `json:"status"`
	Quality        string  `json:"quality"`
}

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
	FaultIDs       []int            `json:"faultIds"`
	PartID         *int             `json:"partId"`
	PartQuantity   int              `json:"partQuantity"`
	Parts          []OrderPartInput `json:"parts"`
}

type LookupItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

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
