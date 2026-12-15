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

func TestSeparatePlayers(t *testing.T) {
	s := &sessions{tokens: make(map[string]*player)}
	out := make(chan *player, 2)
	for i := 0; i < 2; i++ {
		go func() {
			w := request(http.HandlerFunc(s.open), "POST", "/api/v1/guests", nil)
			r := httptest.NewRequest("GET", "/api/v1/me", nil)
			r.AddCookie(w.Result().Cookies()[0])
			out <- s.playerFor(r)
		}()
	}
	first, second := <-out, <-out
	first.mu.Lock()
	first.profile.Sellos = 42
	first.mu.Unlock()
	if first == second || second.snapshot().Sellos != 0 {
		t.Fatal("players share a profile")
	}
}

func TestMeRequiresSession(t *testing.T) {
	handler := routes()
	if w := request(handler, "GET", "/api/v1/me", nil); w.Code != 401 {
		t.Fatalf("anonymous status: %d", w.Code)
	}
	created := request(handler, "POST", "/api/v1/guests", nil)
	me := request(handler, "GET", "/api/v1/me", created.Result().Cookies()[0])
	if me.Code != 200 || me.Body.String() != created.Body.String() {
		t.Fatalf("profile mismatch: %d %s", me.Code, me.Body.String())
	}
}
