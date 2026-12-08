package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"service-center-go/internal/models"
)

func TestDirectoryIntegration(t *testing.T) {
	if os.Getenv("SERVICE_CENTER_INTEGRATION") != "1" {
		t.Skip("local database integration disabled")
	}
	app := NewApp()
	app.startup(context.Background())
	t.Cleanup(func() { app.shutdown(context.Background()) })
	login := func(name, password string) {
		t.Helper()
		if response := app.Login(name, password); !response.Success {
			t.Fatal(response.Message)
		}
	}
	login("admin", "admin123")
	address, err := app.GetDirectoryLookups("clients")
	if err != nil {
		t.Fatal(err)
	}
	equipment, err := app.GetDirectoryLookups("items")
	if err != nil {
		t.Fatal(err)
	}
	first := func(lists map[string][]models.LookupItem, key string) int {
		t.Helper()
		if len(lists[key]) == 0 {
			t.Fatalf("empty lookup: %s", key)
		}
		return lists[key][0].ID
	}
	stamp := fmt.Sprint(time.Now().UnixNano())
	contact := models.DirectoryRecord{
		HouseNumber: "9", Phone: "+7" + stamp[len(stamp)-10:],
		CityID: first(address, "city_id"), StreetID: first(address, "street_id"),
	}
	company := contact
	company.OKCode, company.Abbreviation = "45.31", "ООО"
	company.HeadSurname, company.HeadFirstName = "Тестов", "Иван"
	company.INN, company.PaymentAccount, company.CorrAccount = stamp[len(stamp)-12:], "1"+stamp, "30101810145250000974"
	company.BankID = first(address, "bank_id")
	check := func(response ActionResult) {
		t.Helper()
		if !response.Success {
			t.Fatal(response.Message)
		}
	}
	add := func(section string, record models.DirectoryRecord, unique string) models.DirectoryRecord {
		t.Helper()
		check(app.SaveDirectoryRecord(record))
		list, err := app.GetDirectory(section)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range list.Rows {
			for _, value := range row.Values {
				if row.Kind == record.Kind && value == unique {
					t.Cleanup(func() {
						login("admin", "admin123")
						app.DeleteDirectoryRecord(row.Kind, row.ID)
					})
					saved, err := app.GetDirectoryRecord(row.Kind, row.ID)
					if err != nil {
						t.Fatal(err)
					}
					return saved
				}
			}
		}
		t.Fatalf("new %s record is missing from the directory", record.Kind)
		return models.DirectoryRecord{}
	}

	person := contact
	person.Kind, person.Surname, person.FirstName = "individual", "Тестов", "Иван"
	person = add("clients", person, person.Phone)
	company.Kind, company.Name = "legal", "TEST legal "+stamp
	legal := add("clients", company, company.Name)
	company.Kind, company.Name = "suppliers", "TEST supplier "+stamp
	supplier := add("suppliers", company, company.Name)
	device := models.DirectoryRecord{
		Kind: "items", SerialNumber: "TEST " + stamp, ItemTypeID: first(equipment, "item_type_id"), BrandID: first(equipment, "brand_id"),
	}
	device = add("items", device, device.SerialNumber)

	person.ApartmentNumber = "5"
	legal.HeadPatronymic = "Иванович"
	supplier.Phone = "+70000000001"
	device.OperationMonths = 10
	for _, record := range []models.DirectoryRecord{person, legal, supplier, device} {
		check(app.SaveDirectoryRecord(record))
		actual, err := app.GetDirectoryRecord(record.Kind, record.ID)
		if err != nil || actual != record {
			t.Fatalf("updated %s record did not round-trip: %v", record.Kind, err)
		}
	}
	if response := app.SaveDirectoryRecord(models.DirectoryRecord{Kind: "items"}); response.Success {
		t.Fatal("empty equipment record accepted")
	}

	masters, err := app.GetMastersLookup()
	if err != nil || len(masters) == 0 {
		t.Fatalf("test requires an active master: %v", err)
	}
	orderNumber := "ORD-" + stamp
	check(app.CreateOrder(models.OrderInputDTO{
		OrderNumber: orderNumber, ItemID: device.ID, ClientID: person.ID, ClientType: person.Kind,
		MasterID: masters[0].ID, AcceptanceDate: time.Now().Format("2006-01-02"), WarrantyMonths: 6,
		Status: "diagnostics", Quality: "success",
	}))
	t.Cleanup(func() { app.db.Exec("DELETE FROM orders WHERE order_number=$1", orderNumber) })
	check(app.CreateSparePart(models.SparePartInputDTO{Article: orderNumber, Name: "Тестовая деталь", SupplierID: supplier.ID}))
	t.Cleanup(func() { app.db.Exec("DELETE FROM spare_parts WHERE article=$1", orderNumber) })
	if _, err := app.db.Exec("INSERT INTO discount_cards(card_number,discount_percent,client_type,client_id) VALUES($1,0,$2,$3)",
		stamp, legal.Kind, legal.ID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.db.Exec("DELETE FROM discount_cards WHERE card_number=$1", stamp) })
	for _, record := range []models.DirectoryRecord{person, legal, supplier, device} {
		if response := app.DeleteDirectoryRecord(record.Kind, record.ID); response.Success {
			t.Fatalf("deleted linked %s record", record.Kind)
		}
	}

	login("manager", "manager123")
	if _, err := app.GetDirectoryRecord(supplier.Kind, supplier.ID); err == nil ||
		app.SaveDirectoryRecord(supplier).Success || app.DeleteDirectoryRecord(supplier.Kind, supplier.ID).Success {
		t.Fatal("manager has access to supplier records")
	}
	check(app.SaveDirectoryRecord(person))
	login("warehouse", "wh123")
	if _, err := app.GetDirectoryLookups("clients"); err == nil ||
		app.SaveDirectoryRecord(device).Success || app.DeleteDirectoryRecord(person.Kind, person.ID).Success {
		t.Fatal("warehouse has access to client or equipment records")
	}
	check(app.SaveDirectoryRecord(supplier))
	login("master", "master123")
	if _, err := app.GetDirectory("items"); err == nil {
		t.Fatal("master has access to the equipment directory")
	}

	login("admin", "admin123")
	for query, value := range map[string]string{
		"DELETE FROM orders WHERE order_number=$1":        orderNumber,
		"DELETE FROM spare_parts WHERE article=$1":        orderNumber,
		"DELETE FROM discount_cards WHERE card_number=$1": stamp,
	} {
		if _, err := app.db.Exec(query, value); err != nil {
			t.Fatal(err)
		}
	}
	for _, record := range []models.DirectoryRecord{person, legal, supplier, device} {
		check(app.DeleteDirectoryRecord(record.Kind, record.ID))
		if _, err := app.GetDirectoryRecord(record.Kind, record.ID); err == nil || !strings.Contains(err.Error(), "не найдена") {
			t.Fatalf("deleted %s record is still accessible: %v", record.Kind, err)
		}
	}
}
