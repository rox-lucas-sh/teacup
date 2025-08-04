package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var logFile *os.File

func main() {
	file, err := os.Open("log.txt")
	if err != nil {
		log.Fatalf("Erro ao abrir o arquivo de log: %v", err)
	}
	logFile = file

	http.HandleFunc("POST /", LogHandler)
	http.HandleFunc("GET /", GetHandler)

	http.ListenAndServe(":8080", nil)
}

func LogHandler(w http.ResponseWriter, r *http.Request) {
	// Lógica para processar logs recebidos
	log.Println("Log received")

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Erro ao ler o corpo da requisição: %v", err)
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(logFile, "%s | %s\n", timestamp, string(bodyBytes))
	if err := logFile.Sync(); err != nil {
		log.Printf("Erro ao sincronizar o arquivo de log: %v", err)
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Log received successfully")
}

func GetHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "GET request received: %s", r.URL.Path)
	data, err := io.ReadAll(logFile)
	if err != nil {
		log.Printf("Erro ao ler o arquivo de log: %v", err)
		http.Error(w, "Erro ao ler o arquivo de log", http.StatusInternalServerError)
		return
	}
	w.Write(data)
}
