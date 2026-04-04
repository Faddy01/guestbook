package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Entry struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Message string `json:"message"`
	Date    string `json:"date"`
}

var (
	entries []Entry
	mu      sync.Mutex
	nextID  = 1
)

func init() {
	entries = []Entry{
		{ID: 1, Name: "Alice", Message: "Great guestbook! Love the design.", Date: "2026-04-01"},
		{ID: 2, Name: "Bob", Message: "Deployed this on Kubernetes — works like a charm!", Date: "2026-04-02"},
	}
	nextID = 3
}

func guestbookHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)

	case http.MethodPost:
		var entry Entry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		if entry.Name == "" || entry.Message == "" {
			http.Error(w, "Name and message are required", http.StatusBadRequest)
			return
		}
		mu.Lock()
		entry.ID = nextID
		nextID++
		entry.Date = time.Now().Format("2006-01-02")
		entries = append(entries, entry)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(entry)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)
	http.HandleFunc("/guestbook", guestbookHandler)

	fmt.Println("Guestbook app running on port 3000...")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
