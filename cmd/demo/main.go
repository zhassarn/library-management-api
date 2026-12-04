package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"library-management-api/internal/config"
	"library-management-api/internal/models"
	"library-management-api/internal/services"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "expired-token":
		expiredToken(os.Args[2:])
	case "concurrent-loans":
		concurrentLoans(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Println("Қолданылуы:")
	fmt.Println("  go run ./cmd/demo expired-token [-user 1] [-role ADMIN]")
	fmt.Println("  go run ./cmd/demo concurrent-loans -token <ADMIN_JWT> [-book 5] [-reader-a 1] [-reader-b 2] [-n 10] [-url http://localhost:8080]")
	os.Exit(2)
}

func expiredToken(args []string) {
	fs := flag.NewFlagSet("expired-token", flag.ExitOnError)
	userID := fs.Int("user", 1, "пайдаланушы ID")
	role := fs.String("role", models.RoleAdmin, "рөл")
	fs.Parse(args)

	if err := config.LoadDotEnv(".env"); err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	tokens := services.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	issuedAt := time.Now().Add(-cfg.JWTTTL - time.Hour)
	token, expiresAt, err := tokens.GenerateAt(&models.User{ID: *userID, Role: *role}, issuedAt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Мерзімі өткен токен (expiresAt = %s):\n%s\n", expiresAt.Format(time.RFC3339), token)
}

func concurrentLoans(args []string) {
	fs := flag.NewFlagSet("concurrent-loans", flag.ExitOnError)
	baseURL := fs.String("url", "http://localhost:8080", "сервер адресі")
	token := fs.String("token", "", "ADMIN JWT токені")
	bookID := fs.Int("book", 5, "кітап ID")
	readerA := fs.Int("reader-a", 1, "бірінші оқырман ID")
	readerB := fs.Int("reader-b", 2, "екінші оқырман ID")
	n := fs.Int("n", 10, "бір мезгілдегі сұраныстар саны")
	fs.Parse(args)
	if *token == "" {
		usage()
	}

	type result struct {
		index  int
		status int
		body   string
	}
	results := make([]result, *n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 15 * time.Second}

	for i := 0; i < *n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			reader := *readerA
			if i%2 == 1 {
				reader = *readerB
			}
			payload, _ := json.Marshal(models.LoanInput{BookID: *bookID, ReaderID: reader})
			req, _ := http.NewRequest(http.MethodPost, *baseURL+"/api/loans", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+*token)
			<-start
			resp, err := client.Do(req)
			if err != nil {
				results[i] = result{index: i + 1, body: err.Error()}
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			results[i] = result{index: i + 1, status: resp.StatusCode, body: string(bytes.TrimSpace(body))}
		}(i)
	}
	close(start)
	wg.Wait()

	success := 0
	for _, r := range results {
		if r.status == http.StatusCreated {
			success++
		}
		fmt.Printf("#%02d -> %d %s\n", r.index, r.status, r.body)
	}
	fmt.Printf("\nБарлығы: %d сұраныс, сәтті (201): %d, бас тартылды: %d\n", *n, success, *n-success)
}
