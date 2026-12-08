package repository

import (
	"service-center-go/internal/models"
	"testing"
)

func TestDirectoryFieldFormats(t *testing.T) {
	person := models.DirectoryRecord{
		Kind: "individual", CityID: 1, StreetID: 1, HouseNumber: "50/2", ApartmentNumber: "12А",
		Phone: "+7 (923) 111-22-33", FirstName: "Анна-Мария", Surname: "О’Коннор",
	}
	company := models.DirectoryRecord{
		Kind: "legal", CityID: 1, StreetID: 1, HouseNumber: "12 корп. 2", Phone: "+79231112233",
		Name: "ООО «Пример»", Abbreviation: "ООО", OKCode: "45.31.1",
		HeadSurname: "Петров", HeadFirstName: "Иван", INN: "001234567890", BankID: 1,
		PaymentAccount: "00000123456789012345", CorrAccount: "00001123456789012345",
	}
	for _, valid := range []models.DirectoryRecord{person, company} {
		if _, _, err := directoryFields(valid); err != nil {
			t.Fatalf("%s: %v", valid.Kind, err)
		}
	}
	for _, tc := range []struct {
		name   string
		record models.DirectoryRecord
		change func(*models.DirectoryRecord)
	}{
		{"letters in phone", person, func(d *models.DirectoryRecord) { d.Phone = "abc" }},
		{"short phone", person, func(d *models.DirectoryRecord) { d.Phone = "+7923" }},
		{"malformed phone", person, func(d *models.DirectoryRecord) { d.Phone = "+7 ((923) 1112233" }},
		{"negative house", person, func(d *models.DirectoryRecord) { d.HouseNumber = "-5" }},
		{"negative apartment", person, func(d *models.DirectoryRecord) { d.ApartmentNumber = "-2" }},
		{"digits in name", person, func(d *models.DirectoryRecord) { d.FirstName = "123" }},
		{"invalid activity code", company, func(d *models.DirectoryRecord) { d.OKCode = "95x22" }},
		{"invalid tax ID", company, func(d *models.DirectoryRecord) { d.INN = "123456789x" }},
		{"invalid settlement account", company, func(d *models.DirectoryRecord) { d.PaymentAccount = "123" }},
		{"invalid correspondent account", company, func(d *models.DirectoryRecord) { d.CorrAccount = "abc" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.change(&tc.record)
			if _, _, err := directoryFields(tc.record); err == nil {
				t.Fatal("invalid value accepted")
			}
		})
	}
}
