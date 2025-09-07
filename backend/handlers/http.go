package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	appErr "l0/backend/errors"
)

type OrderGetter interface {
	Get(id string) ([]byte, bool)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func GetOrderHandler(getter OrderGetter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/order/"))
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": appErr.ErrEmptyID.Error()})
			return
		}
		b, ok := getter.Get(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": appErr.ErrNotFound.Error()})
			return
		}
		if !json.Valid(b) {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": appErr.ErrBadRequest.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(b)
	})
}
