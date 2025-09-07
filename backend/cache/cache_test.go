package cache

import "testing"

func TestCacheSetGet(t *testing.T) {
	c := New()
	c.Set("a", []byte("{}"))
	if b, ok := c.Get("a"); !ok || string(b) != "{}" {
		t.Fatal("not found or mismatch")
	}
}
