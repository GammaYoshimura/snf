package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTripRejectsClientReward(t *testing.T) {
	handler := routes()
	created := request(handler, "POST", "/api/v1/guests", nil)
	cookie := created.Result().Cookies()[0]
	for _, sample := range []struct {
		body   string
		status int
	}{
		{`{"route":"farol","reward":999}`, 400},
		{`{"route":"farol"}`, 200},
	} {
		r := httptest.NewRequest("POST", "/api/v1/trips", strings.NewReader(sample.body))
		r.AddCookie(cookie)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != sample.status {
			t.Fatalf("%s: %d", sample.body, w.Code)
		}
		if sample.status == 400 && request(handler, http.MethodGet, "/api/v1/me", cookie).Body.String() != created.Body.String() {
			t.Fatal("invalid request changed the profile")
		}
	}
}
