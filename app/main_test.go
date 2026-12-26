package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestFaultsAreCountedAndHealthStaysGreen(t *testing.T) {
	for rate, want := range map[float64]int{0: 200, 1: 500} {
		h := handler(rate)
		if got := get(h, "/").Code; got != want {
			t.Errorf("rate %v: GET / = %d, want %d", rate, got, want)
		}
		if got := get(h, "/healthz").Code; got != 200 {
			t.Errorf("rate %v: GET /healthz = %d", rate, got)
		}
		if get(h, "/nope").Code != 404 {
			t.Error("unknown path should be 404")
		}
		line := map[int]string{200: `code="200"} 1`, 500: `code="500"} 1`}[want]
		if body := get(h, "/metrics").Body.String(); !strings.Contains(body, line) {
			t.Errorf("rate %v: metrics missing %q:\n%s", rate, line, body)
		}
	}
}

func TestFaultRate(t *testing.T) {
	for _, bad := range []string{"x", "-0.1", "1.5", "NaN"} {
		if _, err := faultRate(bad); err == nil {
			t.Errorf("faultRate(%q) accepted", bad)
		}
	}
	if f, err := faultRate("0.5"); err != nil || f != 0.5 {
		t.Errorf("faultRate(0.5) = %v, %v", f, err)
	}
}
