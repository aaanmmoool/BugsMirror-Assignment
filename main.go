package main

import (
	"log"
	"net/http"

	"complaintportal/internal/server"
)

func main() {
	srv := server.New()

	log.Println("Starting Complaint Portal API on :8080")
	if err := http.ListenAndServe(":8080", srv.Mux()); err != nil {
		log.Fatal(err)
	}
}


