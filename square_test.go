package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSquare(t *testing.T) {
	w := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(w, httptest.NewRequest("GET", "/square?n=-3", nil))
	if w.Body.String() != "9" {
		t.Fatal(w.Body.String())
	}
}
