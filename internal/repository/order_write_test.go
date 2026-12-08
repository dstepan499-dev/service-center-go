package repository

import (
	"math"
	"service-center-go/internal/models"
	"strings"
	"testing"
	"time"
)

func validOrder() models.OrderInputDTO {
	return models.OrderInputDTO{OrderNumber: "ORD-2026-001", ItemID: 1, ClientType: "individual", ClientID: 1, MasterID: 3, AcceptanceDate: "2020-12-04", WarrantyMonths: 6, TotalCost: 1500, Status: "diagnostics", Quality: "success"}
}
func TestValidateOrder(t *testing.T) {
	cases := []struct {
		name   string
		change func(*models.OrderInputDTO)
	}{
		{"empty number", func(d *models.OrderInputDTO) { d.OrderNumber = " " }},
		{"long number", func(d *models.OrderInputDTO) { d.OrderNumber = strings.Repeat("x", 31) }},
		{"negative number", func(d *models.OrderInputDTO) { d.OrderNumber = "-123" }},
		{"number with arbitrary symbols", func(d *models.OrderInputDTO) { d.OrderNumber = "ORD-???" }},
		{"missing item", func(d *models.OrderInputDTO) { d.ItemID = 0 }},
		{"bad date", func(d *models.OrderInputDTO) { d.AcceptanceDate = "2026-02-30" }},
		{"future intake", func(d *models.OrderInputDTO) { d.AcceptanceDate = time.Now().AddDate(0, 0, 1).Format(time.DateOnly) }},
		{"negative cost", func(d *models.OrderInputDTO) { d.TotalCost = -1 }},
		{"fractional kopeck", func(d *models.OrderInputDTO) { d.TotalCost = 1.001 }},
		{"nan cost", func(d *models.OrderInputDTO) { d.TotalCost = math.NaN() }},
		{"infinite cost", func(d *models.OrderInputDTO) { d.TotalCost = math.Inf(1) }},
		{"zero warranty", func(d *models.OrderInputDTO) { d.WarrantyMonths = 0 }},
		{"client type", func(d *models.OrderInputDTO) { d.ClientType = "invalid" }},
		{"status", func(d *models.OrderInputDTO) { d.Status = "invalid" }},
		{"quality", func(d *models.OrderInputDTO) { d.Quality = "invalid" }},
		{"duplicate fault", func(d *models.OrderInputDTO) { d.FaultIDs = []int{1, 1} }},
		{"zero quantity", func(d *models.OrderInputDTO) { d.Parts = []models.OrderPartInput{{PartID: 1, Quantity: 0}} }},
		{"duplicate part", func(d *models.OrderInputDTO) {
			d.Parts = []models.OrderPartInput{{PartID: 1, Quantity: 1}, {PartID: 1, Quantity: 2}}
		}},
		{"early issue", func(d *models.OrderInputDTO) { s := "2020-12-03"; d.Status, d.IssueDate = "issued", &s }},
		{"issue date during diagnostics", func(d *models.OrderInputDTO) { d.IssueDate = &d.AcceptanceDate }},
		{"future issue", func(d *models.OrderInputDTO) {
			s := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
			d.Status, d.IssueDate = "issued", &s
		}},
	}
	if err := ValidateOrder(validOrder()); err != nil {
		t.Fatal(err)
	}
	short := validOrder()
	short.OrderNumber = "ORD-123"
	short.TotalCost = 1234.56
	if err := ValidateOrder(short); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := validOrder()
			c.change(&d)
			if ValidateOrder(d) == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateExistingOrderNumber(t *testing.T) {
	order := validOrder()
	order.OrderNumber = "OLD-123"
	if err := validateOrder(order, "OLD-123"); err != nil {
		t.Fatal(err)
	}
	if err := validateOrder(order, "OLD-456"); err == nil {
		t.Fatal("accepted changing an order number to an invalid format")
	}
}

func TestHashPassword(t *testing.T) {
	if got := HashPassword("admin123"); got != "240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9" {
		t.Fatalf("unexpected SHA-256: %s", got)
	}
}
