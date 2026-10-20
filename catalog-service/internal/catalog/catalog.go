package catalog

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

var ErrInvalid = errors.New("invalid product: name, positive minor price, supported currency and active status are required")

type Product struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	PriceMinor int64     `json:"price_minor"`
	Currency   string    `json:"currency"`
	Active     bool      `json:"active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type Input struct {
	Name       string `json:"name"`
	PriceMinor int64  `json:"price_minor"`
	Currency   string `json:"currency"`
	Active     *bool  `json:"active"`
}

func (p Input) Validate() error {
	if strings.TrimSpace(p.Name) == "" || len(p.Name) > 200 || p.PriceMinor < 1 || p.PriceMinor > 99999999 || p.Active == nil {
		return ErrInvalid
	}
	switch p.Currency {
	case "usd", "cad", "eur", "gbp":
		return nil
	}
	return ErrInvalid
}

type Repository interface {
	Save(context.Context, int64, Input) (Product, error)
	Batch(context.Context, []int64) ([]Product, error)
}
type Postgres struct{ DB *sql.DB }

const cols = "id,name,price_minor,currency,active,created_at,updated_at"

func scan(row interface{ Scan(...any) error }) (p Product, err error) {
	err = row.Scan(&p.ID, &p.Name, &p.PriceMinor, &p.Currency, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	return
}
func (r Postgres) Save(ctx context.Context, id int64, in Input) (Product, error) {
	if err := in.Validate(); err != nil {
		return Product{}, err
	}
	if id == 0 {
		return scan(r.DB.QueryRowContext(ctx, "INSERT INTO products(name,price_minor,currency,active) VALUES($1,$2,$3,$4) RETURNING "+cols, in.Name, in.PriceMinor, in.Currency, *in.Active))
	}
	return scan(r.DB.QueryRowContext(ctx, "UPDATE products SET name=$2,price_minor=$3,currency=$4,active=$5,updated_at=now() WHERE id=$1 RETURNING "+cols, id, in.Name, in.PriceMinor, in.Currency, *in.Active))
}
func (r Postgres) Batch(ctx context.Context, ids []int64) ([]Product, error) {
	// A single statement provides one consistent database snapshot for the batch.
	rows, err := r.DB.QueryContext(ctx, "SELECT "+cols+" FROM products WHERE id=ANY($1) ORDER BY id", ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Product, 0, len(ids))
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
