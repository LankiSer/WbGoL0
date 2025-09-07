package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeGetter struct{ m map[string][]byte }

func (f fakeGetter) Get(id string) ([]byte, bool) { b, ok := f.m[id]; return b, ok }

func TestGetOrderHandler_OK(t *testing.T) {
	fg := fakeGetter{m: map[string][]byte{"id": []byte(`{"order_uid":"id"}`)}}
	h := GetOrderHandler(fg)
	req := httptest.NewRequest(http.MethodGet, "/order/id", nil)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != 200 {
		t.Fatalf("code=%d", rw.Code)
	}
}

func TestGetOrderHandler_NotFound(t *testing.T) {
	fg := fakeGetter{m: map[string][]byte{}}
	h := GetOrderHandler(fg)
	req := httptest.NewRequest(http.MethodGet, "/order/no", nil)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != 404 {
		t.Fatalf("code=%d", rw.Code)
	}
}
