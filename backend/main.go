package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
)

// --- Structs ---
type CreateChapterRequest struct { Name string `json:"name"` }
type CodexEntry struct { ID string `json:"id"`; Title string `json:"title"`; Type string `json:"type"`; Content string `json:"content"` }

// --- Helper Functions ---
func slugify(s string) string {
	s = strings.ToLower(s)
	reg := regexp.MustCompile("[^a-z0-9-]+")
	s = reg.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// --- HTTP Handlers ---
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
	case "OPTIONS": w.WriteHeader(http.StatusOK); return
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		files, err := os.ReadDir("./manuscript")
		if err != nil { http.Error(w, "Unable to list chapters", http.StatusInternalServerError); return }
		var chapters []string
		for _, file := range files {
			if !file.IsDir() { chapters = append(chapters, file.Name()) }
		}
		json.NewEncoder(w).Encode(chapters)
	case "POST":
		var req CreateChapterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "Invalid request body", http.StatusBadRequest); return }
		if req.Name == "" { http.Error(w, "Chapter name is required", http.StatusBadRequest); return }
		filePath := "./manuscript/" + req.Name
		if err := os.WriteFile(filePath, []byte(""), 0644); err != nil { http.Error(w, "Failed to create chapter", http.StatusInternalServerError); return }
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "Chapter '%s' created successfully.", req.Name)
	default: http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func singleChapterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	fileName := strings.TrimPrefix(r.URL.Path, "/api/chapters/")
	filePath := "./manuscript/" + fileName
	switch r.Method {
	case "OPTIONS": w.WriteHeader(http.StatusOK); return
	case "GET":
		content, err := os.ReadFile(filePath)
		if err != nil { http.Error(w, "Chapter not found", http.StatusNotFound); return }
		w.Header().Set("Content-Type", "text/plain")
		w.Write(content)
	case "POST":
		newContent, err := io.ReadAll(r.Body)
		if err != nil { http.Error(w, "Unable to read request", http.StatusInternalServerError); return }
		if err := os.WriteFile(filePath, newContent, 0644); err != nil { http.Error(w, "Unable to save chapter", http.StatusInternalServerError); return }
		fmt.Fprint(w, "Chapter saved successfully.")
	case "DELETE":
		err := os.Remove(filePath)
		if err != nil { http.Error(w, "Unable to delete chapter", http.StatusInternalServerError); return }
		fmt.Fprintf(w, "Chapter '%s' deleted successfully.", fileName)
	default: http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Handler for the COLLECTION of codex entries (/api/codex)
func codexCollectionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	switch r.Method {
	case "OPTIONS": w.WriteHeader(http.StatusOK); return
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		files, err := os.ReadDir("./codex")
		if err != nil { http.Error(w, "Unable to list codex entries", http.StatusInternalServerError); return }
		var entries []CodexEntry
		for _, file := range files {
			if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
				content, err := os.ReadFile("./codex/" + file.Name())
				if err != nil { log.Printf("Skipping unreadable codex file %s: %v", file.Name(), err); continue }
				var entry CodexEntry
				if err := json.Unmarshal(content, &entry); err != nil { log.Printf("Skipping invalid codex file %s: %v", file.Name(), err); continue }
				entries = append(entries, entry)
			}
		}
		json.NewEncoder(w).Encode(entries)
	case "POST":
		var newEntry CodexEntry
		if err := json.NewDecoder(r.Body).Decode(&newEntry); err != nil { http.Error(w, "Invalid request body", http.StatusBadRequest); return }
		newEntry.ID = slugify(newEntry.Title)
		fileName := newEntry.ID + ".json"
		filePath := "./codex/" + fileName
		jsonData, err := json.MarshalIndent(newEntry, "", "  ")
		if err != nil { http.Error(w, "Failed to serialize entry", http.StatusInternalServerError); return }
		if err := os.WriteFile(filePath, jsonData, 0644); err != nil { http.Error(w, "Failed to create codex entry file", http.StatusInternalServerError); return }
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newEntry)
	default: http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Handler for a SINGLE codex entry (/api/codex/some-id)
func singleCodexEntryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	id := strings.TrimPrefix(r.URL.Path, "/api/codex/")
	filePath := "./codex/" + id + ".json"
	switch r.Method {
	case "OPTIONS": w.WriteHeader(http.StatusOK); return
	case "GET":
		content, err := os.ReadFile(filePath)
		if err != nil { http.Error(w, "Entry not found", http.StatusNotFound); return }
		w.Header().Set("Content-Type", "application/json")
		w.Write(content)
	case "POST":
		var updatedEntry CodexEntry
		if err := json.NewDecoder(r.Body).Decode(&updatedEntry); err != nil { http.Error(w, "Invalid request body", http.StatusBadRequest); return }
		updatedEntry.ID = id
		jsonData, err := json.MarshalIndent(updatedEntry, "", "  ")
		if err != nil { http.Error(w, "Failed to serialize entry", http.StatusInternalServerError); return }
		if err := os.WriteFile(filePath, jsonData, 0644); err != nil { http.Error(w, "Failed to update entry", http.StatusInternalServerError); return }
		json.NewEncoder(w).Encode(updatedEntry)
	case "DELETE":
		if err := os.Remove(filePath); err != nil { http.Error(w, "Failed to delete entry", http.StatusInternalServerError); return }
		fmt.Fprintf(w, "Entry '%s' deleted successfully.", id)
	default: http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/api/hello", helloHandler)
	http.HandleFunc("/api/chapters", chaptersHandler)
	http.HandleFunc("/api/chapters/", singleChapterHandler)
	
	// Registering the two distinct codex handlers correctly.
	http.HandleFunc("/api/codex", codexCollectionHandler) // For the collection
	http.HandleFunc("/api/codex/", singleCodexEntryHandler) // For single entries

	fmt.Println("Backend server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}