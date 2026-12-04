package repository

import (
	"math"
	"service-center-go/internal/models"
	"strings"
	"testing"
)

func validOrder() models.OrderInputDTO {
	return models.OrderInputDTO{OrderNumber: "TEST", ItemID: 1, ClientType: "individual", ClientID: 1, MasterID: 3, AcceptanceDate: "2026-12-04", WarrantyMonths: 6, TotalCost: 1500, Status: "diagnostics", Quality: "success"}
}
func TestValidateOrder(t *testing.T) {
	cases := []struct {
		name   string
		change func(*models.OrderInputDTO)
	}{
		{"empty number", func(d *models.OrderInputDTO) { d.OrderNumber = " " }},
		{"long number", func(d *models.OrderInputDTO) { d.OrderNumber = strings.Repeat("x", 31) }},
		{"missing item", func(d *models.OrderInputDTO) { d.ItemID = 0 }},
		{"bad date", func(d *models.OrderInputDTO) { d.AcceptanceDate = "2026-02-30" }},
		{"negative cost", func(d *models.OrderInputDTO) { d.TotalCost = -1 }},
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
		{"early issue", func(d *models.OrderInputDTO) { s := "2026-12-03"; d.IssueDate = &s }},
	}
	if err := ValidateOrder(validOrder()); err != nil {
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

func TestHashPassword(t *testing.T) {
	if got := HashPassword("admin123"); got != "240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9" {
		t.Fatalf("unexpected SHA-256: %s", got)
	}
}
