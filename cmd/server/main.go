package main

import (
	"log"
	"net/http"
	"time"

	"github.com/tomimulhartono/golang-crud-modal/internal/database"
	"github.com/tomimulhartono/golang-crud-modal/internal/mahasiswa"
	"github.com/tomimulhartono/golang-crud-modal/web"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	h, err := mahasiswa.NewHandler(mahasiswa.NewRepository(db), web.Templates)
	if err != nil {
		log.Fatalf("load templates: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.Index)
	mux.HandleFunc("GET /mahasiswa/get_form", h.GetForm)
	mux.HandleFunc("POST /mahasiswa/store", h.Store)
	mux.HandleFunc("POST /mahasiswa/delete", h.Delete)

	srv := &http.Server{
		Addr:              ":8000",
		Handler:           http.NewCrossOriginProtection().Handler(http.MaxBytesHandler(mux, 1<<20)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("listening on :8000")
	log.Fatal(srv.ListenAndServe())
}
