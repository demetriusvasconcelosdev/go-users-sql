package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	t.Chdir(t.TempDir())
	s := open()
	h := handler(s)
	for body, code := range map[string]int{`{"first_name":"Alex","last_name":"Doe","biography":"Writes software and tests."}`: 201, "{}": 400} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/users", strings.NewReader(body)))
		if w.Code != code {
			t.Fatal(w.Code)
		}
	}
	if len(s.All()) != 1 {
		t.Fatal("entry count")
	}
}
