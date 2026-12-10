package main

import (
	"go-users-sql/internal/application"
	"go-users-sql/internal/storage"
	"go-users-sql/internal/transport"
)

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	t.Chdir(t.TempDir())
	s := storage.Open()
	h := transport.Handler(application.Service{Repository: s})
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
