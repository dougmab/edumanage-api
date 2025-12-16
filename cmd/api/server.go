package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"

	mw "github.com/dougmab/edumanage-api/internals/api/middlewares"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	// err := godotenv.Load()
	// if err != nil {
	// 	log.Println("No .env file found or error loading it:", err)
	// }

	certPath := os.Getenv("CERT_PATH")
	keyPath := os.Getenv("KEY_PATH")

	if certPath == "" {
		certPath = "./certs/server.crt"
	}

	if keyPath == "" {
		keyPath = "./certs/server.key"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, "{\"message\": \"Hello, world!\"}")
	})

	port := 3000

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mw.Cors(mw.ResponseTimer(mw.SecurityHeaders(mux))),
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	fmt.Println("Server is running on port", port)

	err := server.ListenAndServeTLS(certPath, keyPath)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
