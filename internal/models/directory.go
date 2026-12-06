package models

type DirectoryRecord struct {
	ID              int    `json:"id"`
	Kind            string `json:"kind"`
	Surname         string `json:"surname"`
	FirstName       string `json:"first_name"`
	Patronymic      string `json:"patronymic"`
	Name            string `json:"name"`
	OKCode          string `json:"ok_code"`
	Abbreviation    string `json:"abbreviation"`
	HouseNumber     string `json:"house_number"`
	ApartmentNumber string `json:"apartment_number"`
	Phone           string `json:"phone"`
	HeadSurname     string `json:"head_surname"`
	HeadFirstName   string `json:"head_first_name"`
	HeadPatronymic  string `json:"head_patronymic"`
	INN             string `json:"inn"`
	PaymentAccount  string `json:"payment_account"`
	CorrAccount     string `json:"corr_account"`
	BankID          int    `json:"bank_id"`
	StreetID        int    `json:"street_id"`
	CityID          int    `json:"city_id"`
	ItemTypeID      int    `json:"item_type_id"`
	BrandID         int    `json:"brand_id"`
	SerialNumber    string `json:"serial_number"`
	OperationMonths int    `json:"operation_months"`
	PhotoPath       string `json:"photo_path"`
}
