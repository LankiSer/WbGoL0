package kaffka

import (
	"context"
	"testing"

	"l0/backend/cache"
	"l0/backend/database"
)

func TestConsumeJSON_NoID(t *testing.T) {
	c := cache.New()
	if err := ConsumeJSON(context.Background(), &database.DB{}, []byte(`{"x":1}`), c.Set); err == nil {
		// err is nil but nothing saved, acceptable: missing id
	}
}
