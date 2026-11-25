package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

func handler(s Repository) http.Handler {
	var lock sync.Mutex
	mux := http.NewServeMux()
	endpoint := func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		w.Header().Set("Content-Type", "application/json")
		id := r.PathValue("id")
		old, found := s.Get(id)
		if id != "" && !found {
			w.WriteHeader(404)
			return
		}
		enc := json.NewEncoder(w)
		switch r.Method {
		case "GET":
			if found {
				enc.Encode(old)
			} else {
				enc.Encode(s.All())
			}
		case "DELETE":
			if s.Delete(id) != nil {
				w.WriteHeader(500)
				return
			}
			w.WriteHeader(204)
		default:
			var v Record
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&v) != nil || !v.valid() {
				w.WriteHeader(400)
				return
			}
			v.ID = id
			if !found {
				b := make([]byte, 16)
				rand.Read(b)
				b[6] = b[6]&15 | 64
				b[8] = b[8]&63 | 128
				v.ID = fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
			}

			if s.Put(v) != nil {
				w.WriteHeader(500)
				return
			}
			if !found {
				w.WriteHeader(201)
			}
			enc.Encode(v)
		}
	}
	for _, pattern := range []string{"GET /users", "POST /users", "GET /users/{id}", "PUT /users/{id}", "DELETE /users/{id}"} {
		mux.HandleFunc(pattern, endpoint)
	}
	return mux
}
func main() {
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: handler(open()), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
