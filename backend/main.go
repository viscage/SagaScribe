// This file is the entry point for our backend application.
package main

import (
	"fmt" // A package for printing text to the console or to the response
	"log" // A package for logging messages, especially errors
	"net/http" // The main package for building web services in Go
)

// The handler function is what runs for every incoming web request.
// It receives the response writer (w) to send data back to the browser,
// and the request (r) which contains information from the browser.
func handler(w http.ResponseWriter, r *http.Request) {
	// THIS IS THE NEW LINE: The "permission slip" (CORS Header)
	// It tells the browser that any origin ("*") is allowed to access this server.
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Set a response header to let the browser know we're sending plain text.
	w.Header().Set("Content-Type", "text/plain")
	
	// Write our message to the response writer, which sends it to the browser.
	fmt.Fprint(w, "Hello from the SagaScribe Backend!")
}

// The main function is the starting point of our program.
func main() {
	// This tells Go's web server that any request for the main URL ("/")
	// should be handled by our "handler" function.
	http.HandleFunc("/", handler)

	// Print a message to our own terminal to let us know the server has started.
	fmt.Println("Backend server is running on http://localhost:8080")

	// Start the web server on port 8080. If it fails for any reason,
	// it will log the error and the program will exit.
	// The server will run forever until we stop it manually.
	log.Fatal(http.ListenAndServe(":8080", nil))
}