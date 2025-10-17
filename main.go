package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Create a new ServeMux (request multiplexer)
	KV, err := NewKVStore("kvstore.db")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()

	mux.HandleFunc("/lookup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		queryParams := r.URL.Query()

		key := queryParams.Get("key")
	
		value, ok := KV.Get(key)
		if !ok {
			http.Error(w, "key not found", http.StatusNotFound)
		}

		w.Write([]byte(value))

	})

	mux.HandleFunc("/assign", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		queryParams := r.URL.Query()
		key := queryParams.Get("key")
		value := queryParams.Get("value")

		if err := KV.Put(key, value); err != nil {
			panic(err)
		}
		fmt.Fprintln(w, "Hello, world!")
	})

	// Create the server explicitly — more flexible than ListenAndServe directly
	server := &http.Server{
		Addr:    ":1212",
		Handler: mux,
	}

	log.Printf("Server listening on http://localhost%s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
