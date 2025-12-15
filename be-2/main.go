package main

import (
	"log"
	"net/http"
)

func main() {
	
	mux := http.NewServeMux()

	mux.HandleFunc("/" , func(w http.ResponseWriter , r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Response from Backend-2"))
	})

	mux.HandleFunc("/health" , func(w http.ResponseWriter , r *http.Request){
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Println("Backend-1 running on port : 8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}