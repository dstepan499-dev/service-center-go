package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type TableResult struct {
	Columns   []string        `json:"columns"`
	Rows      [][]interface{} `json:"rows"`
	Truncated bool            `json:"truncated"`
}

// ReadTable is used only with fixed application SQL or the restricted report pool.
type tableQuerier interface {
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
}

func ReadTable(ctx context.Context, db tableQuerier, query string, args ...interface{}) (TableResult, error) {
	return readTable(ctx, db, 1000, query, args...)
}

func readTable(ctx context.Context, db tableQuerier, limit int, query string, args ...interface{}) (TableResult, error) {
	result := TableResult{Columns: []string{}, Rows: [][]interface{}{}}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	result.Columns, err = rows.Columns()
	if err != nil {
		return result, err
	}
	for rows.Next() {
		if limit > 0 && len(result.Rows) >= limit {
			result.Truncated = true
			break
		}
		values := make([]interface{}, len(result.Columns))
		dest := make([]interface{}, len(values))
		for i := range values {
			dest[i] = &values[i]
		}
		if err = rows.Scan(dest...); err != nil {
			return result, err
		}
		for i, v := range values {
			switch x := v.(type) {
			case []byte:
				values[i] = string(x)
			case time.Time:
				values[i] = x.Format("2006-01-02")
			}
		}
		result.Rows = append(result.Rows, values)
	}
	return result, rows.Err()
}

type Series struct {
	Labels []string  `json:"labels"`
	Values []float64 `json:"values"`
}
type Dashboard struct {
	Revenue    float64 `json:"revenue"`
	Total      int     `json:"total"`
	Active     int     `json:"active"`
	DefectRate float64 `json:"defectRate"`
	Monthly    Series  `json:"monthly"`
	Statuses   Series  `json:"statuses"`
	Parts      Series  `json:"parts"`
}

func Analytics(ctx context.Context, db *sql.DB, from, to string) (Dashboard, error) {
	d := Dashboard{}
	start, e := time.Parse("2006-01-02", from)
	if e != nil {
		return d, errors.New("укажите дату начала")
	}
	end, e := time.Parse("2006-01-02", to)
	if e != nil || end.Before(start) {
		return d, errors.New("неверный диапазон дат")
	}
	// All metrics use the acceptance-date cohort; revenue counts only issued orders.
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return d, e
	}
	defer tx.Rollback()
	e = tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(total_cost) FILTER(WHERE status='issued'),0),COUNT(*),COUNT(*) FILTER(WHERE status IN ('diagnostics','repair')),COALESCE(100.0*COUNT(*) FILTER(WHERE quality='warranty_defect' AND status='issued')/NULLIF(COUNT(*) FILTER(WHERE status='issued'),0),0) FROM orders WHERE acceptance_date BETWEEN $1 AND $2`, from, to).Scan(&d.Revenue, &d.Total, &d.Active, &d.DefectRate)
	if e != nil {
		return d, e
	}
	queries := []string{
		`SELECT to_char(date_trunc('month',acceptance_date),'YYYY-MM'),COALESCE(SUM(total_cost) FILTER(WHERE status='issued'),0) FROM orders WHERE acceptance_date BETWEEN $1 AND $2 GROUP BY 1 ORDER BY 1`,
		`SELECT status::text,COUNT(*) FROM orders WHERE acceptance_date BETWEEN $1 AND $2 GROUP BY status ORDER BY status`,
		`SELECT p.name,SUM(op.quantity) FROM order_parts op JOIN spare_parts p ON p.id=op.part_id JOIN orders o ON o.id=op.order_id WHERE o.acceptance_date BETWEEN $1 AND $2 GROUP BY p.id,p.name ORDER BY 2 DESC,p.name LIMIT 5`,
	}
	targets := []*Series{&d.Monthly, &d.Statuses, &d.Parts}
	for i, q := range queries {
		r, err := tx.QueryContext(ctx, q, from, to)
		if err != nil {
			return d, err
		}
		s := targets[i]
		s.Labels = []string{}
		s.Values = []float64{}
		for r.Next() {
			var label string
			var value float64
			if err = r.Scan(&label, &value); err != nil {
				r.Close()
				return d, err
			}
			s.Labels = append(s.Labels, label)
			s.Values = append(s.Values, value)
		}
		err = r.Err()
		r.Close()
		if err != nil {
			return d, err
		}
	}
	return d, tx.Commit()
}

func RunReport(ctx context.Context, db *sql.DB, query string) (TableResult, error) {
	q := strings.TrimSpace(query)
	if len(q) > 20000 || !strings.HasPrefix(strings.ToUpper(q), "SELECT ") {
		return TableResult{}, errors.New("разрешён один SELECT-запрос (до 20000 символов)")
	}
	// The database role, not this prefix check, is the security boundary.
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return TableResult{}, fmt.Errorf("отчётное соединение: %w (проверьте миграцию 03_reporting_role.sql)", err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL statement_timeout = '5s'`); err != nil {
		return TableResult{}, err
	}
	result, err := ReadTable(ctx, tx, q)
	if err != nil {
		return result, fmt.Errorf("SQL: %w", err)
	}
	return result, nil
}
