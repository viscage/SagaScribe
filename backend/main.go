package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type CreateChapterRequest struct {
	Name string `json:"name"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, "Hello from the SagaScribe Backend!")
}

func chaptersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return

	case "GET":
		w.Header().Set("Content-Type", "application/json")
		files, err := os.ReadDir("./manuscript")
		if err != nil {
			http.Error(w, "Unable to list chapters", http.StatusInternalServerError)
			return
		}
		var chapters []string
		for _, file := range files {
			if !file.IsDir() {
				chapters = append(chapters, file.Name())
			}
		}
		json.NewEncoder(w).Encode(chapters)

	case "POST":
		var req CreateChapterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "Chapter name is required", http.StatusBadRequest)
			return
		}
		filePath := "./manuscript/" + req.Name
		if err := os.WriteFile(filePath, []byte(""), 0644); err != nil {
			http.Error(w, "Failed to create chapter", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "Chapter '%s' created successfully.", req.Name)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func singleChapterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-control-Allow-Headers", "Content-Type")
	// New: Add DELETE to the list of allowed methods.
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")

	fileName := strings.TrimPrefix(r.URL.Path, "/api/chapters/")
	filePath := "./manuscript/" + fileName

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return

	case "GET":
		content, err := os.ReadFile(filePath)
		if err != nil {
			http.Error(w, "Chapter not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Write(content)

	case "POST":
		newContent, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Unable to read request", http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(filePath, newContent, 0644); err != nil {
			http.Error(w, "Unable to save chapter", http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, "Chapter saved successfully.")

	// New: Handle the DELETE request method.
	case "DELETE":
		err := os.Remove(filePath)
		if err != nil {
			log.Printf("Error deleting file %s: %v", fileName, err)
			http.Error(w, "Unable to delete chapter", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Chapter '%s' deleted successfully.", fileName)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/api/hello", helloHandler)
	http.HandleFunc("/api/chapters", chaptersHandler)
	http.HandleFunc("/api/chapters/", singleChapterHandler)

	fmt.Println("Backend server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}