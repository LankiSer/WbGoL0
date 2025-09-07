package database

import (
	"context"
	"os"
	"testing"
)

func TestRepo_SaveGet_SkipWithoutDB(t *testing.T) {
	if os.Getenv("DB_HOST") == "" {
		t.Skip("no DB env")
	}
	db, err := Connect()
	if err != nil {
		t.Skip("db not available: " + err.Error())
	}
	defer db.Close()
	ctx := context.Background()
	if err := EnsureSchema(ctx, db); err != nil {
		t.Fatal(err)
	}
	js := []byte(`{"order_uid":"t1"}`)
	if err := SaveOrderJSON(ctx, db, "t1", js); err != nil {
		t.Fatal(err)
	}
	got, err := GetOrderJSON(ctx, db, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(js) {
		t.Fatalf("mismatch: %s vs %s", string(got), string(js))
	}
}
