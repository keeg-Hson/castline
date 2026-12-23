package main

import (
	"anchor.example.com/anchor/internal/httpx"
	"anchor.example.com/anchor/web"
	"log"
	"net/http"
	"time"
)

func main() {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) })
	m.Handle("/", web.Handler())
	s := &http.Server{Addr: "127.0.0.1:8080", Handler: httpx.Headers(m), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	log.Fatal(s.ListenAndServe())
}
