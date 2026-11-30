package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	app := testApp(t, true)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)

	res := rr.Result()
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if string(body) != "ok\n" {
		t.Fatalf("body = %q", body)
	}
	if len(res.Cookies()) != 0 {
		t.Fatalf("healthz não deve gravar cookie: %v", res.Cookies())
	}
}
