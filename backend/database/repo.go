package database

import (
	"context"
	"errors"

	appErr "l0/backend/errors"

	"github.com/jackc/pgx/v5"
)

func EnsureSchema(ctx context.Context, db *DB) error {
	_, err := db.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS orders (
			order_uid TEXT PRIMARY KEY,
			data JSONB NOT NULL
		);
	`)
	return err
}

func SaveOrderJSON(ctx context.Context, db *DB, orderUID string, jsonBytes []byte) error {
	if orderUID == "" || len(jsonBytes) == 0 {
		return appErr.ErrBadRequest
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO orders(order_uid, data)
		VALUES($1, $2)
		ON CONFLICT (order_uid) DO UPDATE SET data=EXCLUDED.data
	`, orderUID, jsonBytes)
	return err
}

func GetOrderJSON(ctx context.Context, db *DB, orderUID string) ([]byte, error) {
	if orderUID == "" {
		return nil, appErr.ErrEmptyID
	}
	var b []byte
	row := db.Pool.QueryRow(ctx, `SELECT data FROM orders WHERE order_uid=$1`, orderUID)
	if err := row.Scan(&b); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.ErrNotFound
		}
		return nil, err
	}
	return b, nil
}

func LoadAllOrdersJSON(ctx context.Context, db *DB) (map[string][]byte, error) {
	rows, err := db.Pool.Query(ctx, `SELECT order_uid, data FROM orders`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[string][]byte)
	for rows.Next() {
		var id string
		var b []byte
		if err := rows.Scan(&id, &b); err != nil {
			return nil, err
		}
		res[id] = b
	}
	return res, nil
}
