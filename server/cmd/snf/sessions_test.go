package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuestsHaveDistinctCookies(t *testing.T) {
	handler := routes()
	first := request(handler, "POST", "/api/v1/guests", nil)
	second := request(handler, "POST", "/api/v1/guests", nil)
	a, b := first.Result().Cookies(), second.Result().Cookies()
	if first.Code != 201 || second.Code != 201 || len(a) != 1 || len(b) != 1 || a[0].Value == b[0].Value || !a[0].HttpOnly {
		t.Fatal("expected independent guest sessions")
	}
	if recovered := request(handler, "POST", "/api/v1/guests", a[0]); recovered.Code != 200 {
		t.Fatalf("resume: %d", recovered.Code)
	}
}

func request(handler http.Handler, method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}
