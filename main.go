package main

import (
	"bufio"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func main() {
	log.SetOutput(os.Stdout)

	if len(os.Args) < 2 {
		log.Fatalf("Uso: %s <comando> [argumentos...]", os.Args[0])
	}

	// Prepara o comando a ser executado
	cmd := exec.Command(os.Args[2])
	remoteServer := os.Args[1]
	if cmd == nil || remoteServer == "" {
		log.Fatalf("Comando e servidor remoto devem ser especificados")
	}

	// Captura stdout e stderr do processo filho
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	var wg sync.WaitGroup
	wg.Add(2) // Um para stdout, um para stderr

	httpClient := &http.Client{
		Timeout: 5 * time.Second, // Timeout continua sendo crucial
	}

	// Inicia goroutines para processar cada stream
	go processStream(stdout, remoteServer, httpClient, &wg)
	go processStream(stderr, remoteServer, httpClient, &wg)

	// Inicia o comando e aguarda sua conclusão
	if err := cmd.Start(); err != nil {
		log.Fatalf("Erro ao iniciar o comando: %v", err)
	}

	wg.Wait() // Espera o processamento dos streams terminar

	if err := cmd.Wait(); err != nil {
		log.Printf("Comando finalizado com erro: %v", err)
	}
}

// processStream lê de um stream (stdout/stderr), loga localmente e envia remotamente.
func processStream(stream io.Reader, endpoint string, client *http.Client, wg *sync.WaitGroup) {
	defer wg.Done()
	scanner := bufio.NewScanner(stream)
	for scanner.Scan() {
		line := scanner.Text()

		// 1. Log local
		log.Println(line)

		// Inicia uma goroutine anônima para fazer o POST sem bloquear o loop.
		// Passamos 'line' como argumento para garantir que o valor correto seja usado.
		go func(logLine string) {

			req, err := http.NewRequest("POST", endpoint, strings.NewReader(logLine))
			if err != nil {
				log.Printf("Erro ao criar requisição HTTP: %v", err)
				return
			}
			req.Header.Set("Content-Type", "application/json")

			resp, err := client.Do(req)
			if err != nil {
				log.Printf("Erro ao enviar log via HTTP: %v", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 300 {
				log.Printf("Servidor de log respondeu com status não-OK: %s", resp.Status)
			}
		}(line)

	}
}
