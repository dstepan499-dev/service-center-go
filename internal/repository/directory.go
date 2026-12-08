package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"service-center-go/internal/models"
)

type DirectoryRow struct {
	ID     int           `json:"id"`
	Kind   string        `json:"kind"`
	Values []interface{} `json:"values"`
}

type DirectoryTable struct {
	Columns []string       `json:"columns"`
	Rows    []DirectoryRow `json:"rows"`
}

var (
	personNamePattern    = regexp.MustCompile(`^\p{L}[\p{L}\p{M}]*([ '’\-]\p{L}[\p{L}\p{M}]*)*$`)
	addressNumberPattern = regexp.MustCompile(`^[0-9]*[1-9][0-9]*\p{L}*((/|-| *(к\.?|корп\.?|корпус|стр\.?|строение) *)[0-9]*[1-9][0-9]*\p{L}*)*$`)
	phonePattern         = regexp.MustCompile(`^\+?([0-9]([ -]?[0-9])*[ -]?)?(\([0-9]{2,5}\)[ -]?)?[0-9]([ -]?[0-9])*$`)
	nonPhoneDigits       = regexp.MustCompile(`[^0-9]`)
	okvedPattern         = regexp.MustCompile(`^[0-9]{2}(\.[0-9]|\.[0-9]{2}(\.[0-9]{1,2})?)?$`)
	taxIDPattern         = regexp.MustCompile(`^([0-9]{10}|[0-9]{12})$`)
	bankAccountPattern   = regexp.MustCompile(`^[0-9]{20}$`)
)

var directoryLists = map[string]string{
	"clients": `SELECT 'Физлицо' AS "Тип", concat_ws(' ',surname,first_name,patronymic) AS "Клиент", phone AS "Телефон", id::text, 'individual' FROM individuals
		UNION ALL SELECT 'Организация', name, phone, id::text, 'legal' FROM legal_entities ORDER BY 2, 1, 4`,
	"items": `SELECT i.id AS "ID", t.name AS "Тип", b.name AS "Марка", i.serial_number AS "Серийный номер",
		i.operation_months AS "Эксплуатация, мес.", i.id::text, 'items'
		FROM items i JOIN item_types t ON t.id=i.item_type_id JOIN brands b ON b.id=i.brand_id ORDER BY i.id`,
	"suppliers": `SELECT s.name AS "Поставщик", s.sales_phone AS "Телефон", s.inn AS "ИНН", c.name AS "Город", s.id::text, 'suppliers'
		FROM suppliers s JOIN cities c ON c.id=s.city_id ORDER BY s.name`,
}

var directoryTables = map[string]string{
	"individual": "individuals",
	"legal":      "legal_entities",
	"items":      "items",
	"suppliers":  "suppliers",
}

func ReadDirectory(ctx context.Context, db *sql.DB, name string) (DirectoryTable, error) {
	query, ok := directoryLists[name]
	if !ok {
		return DirectoryTable{}, errors.New("неизвестный справочник")
	}
	data, err := readTable(ctx, db, 0, query)
	if err != nil {
		return DirectoryTable{}, err
	}
	width := len(data.Columns) - 2
	table := DirectoryTable{Columns: data.Columns[:width], Rows: make([]DirectoryRow, 0, len(data.Rows))}
	for _, row := range data.Rows {
		id, err := strconv.Atoi(row[width].(string))
		if err != nil {
			return DirectoryTable{}, err
		}
		table.Rows = append(table.Rows, DirectoryRow{ID: id, Kind: row[width+1].(string), Values: row[:width]})
	}
	return table, nil
}

func DirectoryLookups(ctx context.Context, db *sql.DB, name string) (map[string][]models.LookupItem, error) {
	queries := map[string]string{
		"city_id":   `SELECT id,name FROM cities ORDER BY name`,
		"street_id": `SELECT id,name FROM streets ORDER BY name`,
		"bank_id":   `SELECT id,name || ' (' || bik || ')' FROM banks ORDER BY name`,
	}
	if name == "items" {
		queries = map[string]string{
			"item_type_id": `SELECT id,name FROM item_types ORDER BY name`,
			"brand_id":     `SELECT id,name FROM brands ORDER BY name`,
		}
	}
	lists := make(map[string][]models.LookupItem, len(queries))
	for key, query := range queries {
		rows, err := db.QueryContext(ctx, query)
		items, err := scanLookup(rows, err)
		if err != nil {
			return nil, err
		}
		lists[key] = items
	}
	return lists, nil
}

func ReadDirectoryRecord(ctx context.Context, db *sql.DB, kind string, id int) (models.DirectoryRecord, error) {
	table, ok := directoryTables[kind]
	if !ok || id <= 0 {
		return models.DirectoryRecord{}, errors.New("неверная запись справочника")
	}
	projection := "to_jsonb(d)"
	if kind == "suppliers" {
		projection += " || jsonb_build_object('phone', d.sales_phone)"
	}
	var data []byte
	err := db.QueryRowContext(ctx, "SELECT "+projection+" FROM "+table+" AS d WHERE id=$1", id).Scan(&data)
	if err != nil {
		return models.DirectoryRecord{}, directoryError(err)
	}
	record := models.DirectoryRecord{Kind: kind}
	err = json.Unmarshal(data, &record)
	return record, err
}

func SaveDirectoryRecord(ctx context.Context, db *sql.DB, record models.DirectoryRecord) error {
	table, ok := directoryTables[record.Kind]
	if !ok || record.ID < 0 {
		return errors.New("неверная запись справочника")
	}
	columns, values, err := directoryFields(record)
	if err != nil {
		return err
	}
	params := make([]string, len(values))
	for i := range params {
		params[i] = "$" + strconv.Itoa(i+1)
	}
	args := strings.Join(params, ", ")
	if record.ID == 0 {
		_, err = db.ExecContext(ctx, "INSERT INTO "+table+" ("+columns+") VALUES ("+args+")", values...)
		return directoryError(err)
	}
	query := "UPDATE " + table + " SET (" + columns + ") = (" + args + ") WHERE id=$" + strconv.Itoa(len(params)+1)
	outcome, err := db.ExecContext(ctx, query, append(values, record.ID)...)
	return directoryWriteResult(outcome, err)
}

func DeleteDirectoryRecord(ctx context.Context, db *sql.DB, kind string, id int) error {
	table, ok := directoryTables[kind]
	if !ok || id <= 0 {
		return errors.New("неверная запись справочника")
	}
	if kind == "items" || kind == "suppliers" {
		outcome, err := db.ExecContext(ctx, "DELETE FROM "+table+" WHERE id=$1", id)
		if pgErrorCode(err) == "23503" {
			return errors.New("запись используется в заказах или на складе")
		}
		return directoryWriteResult(outcome, err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockClient(ctx, tx, kind, id, true); err != nil {
		return err
	}
	var used bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM orders WHERE client_type=$1 AND client_id=$2)
		OR EXISTS(SELECT 1 FROM discount_cards WHERE client_type=$1 AND client_id=$2)`, kind, id).Scan(&used)
	if err != nil {
		return err
	}
	if used {
		return errors.New("клиент связан с заказом или дисконтной картой")
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE id=$1", id); err != nil {
		return directoryError(err)
	}
	return tx.Commit()
}

func lockClient(ctx context.Context, tx *sql.Tx, kind string, id int, exclusive bool) error {
	if kind != "individual" && kind != "legal" {
		return errors.New("неверный тип клиента")
	}
	lock := " FOR KEY SHARE"
	if exclusive {
		lock = " FOR UPDATE"
	}
	err := tx.QueryRowContext(ctx, "SELECT id FROM "+directoryTables[kind]+" WHERE id=$1"+lock, id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("клиент не найден")
	}
	return err
}

func directoryFields(d models.DirectoryRecord) (string, []interface{}, error) {
	trim := strings.TrimSpace
	if d.Kind == "items" {
		if d.ItemTypeID <= 0 || d.BrandID <= 0 || trim(d.SerialNumber) == "" || d.OperationMonths < 0 || d.OperationMonths > math.MaxInt32 {
			return "", nil, errors.New("укажите тип, марку, серийный номер и корректный срок эксплуатации")
		}
		return "item_type_id, brand_id, serial_number, operation_months, photo_path",
			[]interface{}{d.ItemTypeID, d.BrandID, trim(d.SerialNumber), d.OperationMonths, optionalDirectoryText(d.PhotoPath)}, nil
	}
	if d.CityID <= 0 || d.StreetID <= 0 || trim(d.HouseNumber) == "" || trim(d.Phone) == "" {
		return "", nil, errors.New("укажите город, улицу, номер дома и телефон")
	}
	phone := trim(d.Phone)
	digitCount := len(nonPhoneDigits.ReplaceAllString(phone, ""))
	if !phonePattern.MatchString(phone) || digitCount < 10 || digitCount > 15 {
		return "", nil, errors.New("укажите телефон из 10–15 цифр")
	}
	if !addressNumberPattern.MatchString(strings.ToLower(trim(d.HouseNumber))) {
		return "", nil, errors.New("укажите корректный номер дома, например 12, 12А или 50/2")
	}
	if d.Kind == "individual" {
		if trim(d.Surname) == "" || trim(d.FirstName) == "" {
			return "", nil, errors.New("укажите фамилию и имя клиента")
		}
		if !personNamePattern.MatchString(trim(d.Surname)) || !personNamePattern.MatchString(trim(d.FirstName)) ||
			(trim(d.Patronymic) != "" && !personNamePattern.MatchString(trim(d.Patronymic))) {
			return "", nil, errors.New("проверьте формат ФИО клиента")
		}
		if apartment := trim(d.ApartmentNumber); apartment != "" && !addressNumberPattern.MatchString(strings.ToLower(apartment)) {
			return "", nil, errors.New("укажите корректный номер квартиры или оставьте поле пустым")
		}
		return "surname, first_name, patronymic, house_number, apartment_number, phone, street_id, city_id",
			[]interface{}{trim(d.Surname), trim(d.FirstName), optionalDirectoryText(d.Patronymic), trim(d.HouseNumber),
				optionalDirectoryText(d.ApartmentNumber), trim(d.Phone), d.StreetID, d.CityID}, nil
	}
	if d.BankID <= 0 || trim(d.Name) == "" || trim(d.OKCode) == "" || trim(d.Abbreviation) == "" ||
		trim(d.HeadSurname) == "" || trim(d.HeadFirstName) == "" || trim(d.INN) == "" ||
		trim(d.PaymentAccount) == "" || trim(d.CorrAccount) == "" {
		return "", nil, errors.New("заполните реквизиты, сведения о руководителе и выберите банк")
	}
	if !personNamePattern.MatchString(trim(d.HeadSurname)) || !personNamePattern.MatchString(trim(d.HeadFirstName)) ||
		(trim(d.HeadPatronymic) != "" && !personNamePattern.MatchString(trim(d.HeadPatronymic))) {
		return "", nil, errors.New("проверьте формат ФИО руководителя")
	}
	if !okvedPattern.MatchString(trim(d.OKCode)) {
		return "", nil, errors.New("укажите код ОКВЭД, например 95.22")
	}
	if !taxIDPattern.MatchString(trim(d.INN)) {
		return "", nil, errors.New("ИНН должен содержать 10 или 12 цифр")
	}
	if !bankAccountPattern.MatchString(trim(d.PaymentAccount)) || !bankAccountPattern.MatchString(trim(d.CorrAccount)) {
		return "", nil, errors.New("расчётный и корреспондентский счета должны содержать по 20 цифр")
	}
	phoneColumn := "phone"
	if d.Kind == "suppliers" {
		phoneColumn = "sales_phone"
	}
	return "name, ok_code, abbreviation, house_number, " + phoneColumn +
			", head_surname, head_first_name, head_patronymic, inn, payment_account, corr_account, bank_id, street_id, city_id",
		[]interface{}{trim(d.Name), trim(d.OKCode), trim(d.Abbreviation), trim(d.HouseNumber), trim(d.Phone),
			trim(d.HeadSurname), trim(d.HeadFirstName), optionalDirectoryText(d.HeadPatronymic), trim(d.INN),
			trim(d.PaymentAccount), trim(d.CorrAccount), d.BankID, d.StreetID, d.CityID}, nil
}

func optionalDirectoryText(value string) interface{} {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return nil
}

func directoryWriteResult(outcome sql.Result, err error) error {
	if err != nil {
		return directoryError(err)
	}
	count, err := outcome.RowsAffected()
	if err == nil && count == 0 {
		return directoryError(sql.ErrNoRows)
	}
	return err
}

func pgErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func directoryError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("запись справочника не найдена")
	}
	switch pgErrorCode(err) {
	case "23505":
		return errors.New("запись с таким уникальным значением уже существует")
	case "23503":
		return errors.New("выбранная связанная запись больше не существует")
	case "23514":
		return errors.New("проверьте формат ИНН, расчётного счёта и другие значения")
	case "22001", "22003":
		return errors.New("значение превышает допустимую длину или диапазон")
	default:
		if err != nil {
			return fmt.Errorf("операция со справочником: %w", err)
		}
		return nil
	}
}
