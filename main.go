package main

import (
	"fmt"       // use for printing text to console
	"math/rand" // use for generating random short keys
	"net/http"  // use for building web server
	"time"      // use for getting current time
)

type URLData struct {
	OriginalURL string // original long URL
	Access      int    // number of access
}

// Create fake database using map
var urlDB = make(map[string]*URLData)

// generateKey creates a random short key
func generateKey() string {

	// characters used for short URL
	const char = "qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890"

	//Create an array with 6 characters.
	key := make([]byte, 6)

	// Pick 6 random characters
	for i := range key {
		key[i] = char[rand.Intn(len(char))]
	}

	// convert array to string and return
	return string(key)
}

// shortenHandler handles creating short URLs
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	// only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Only accept method POST", http.StatusMethodNotAllowed)
		return
	}

	// get URL from form input
	originalURL := r.FormValue("url")
	if originalURL == "" {
		http.Error(w, "you have not entered a URL", http.StatusBadRequest)
		return
	}

	// generate short key
	shortKey := generateKey()

	// create new URL data
	newData := &URLData{
		OriginalURL: originalURL,
		Access:      0, // default is 0 access
	}

	// save to fake database
	urlDB[shortKey] = newData

	// return short link to user
	fmt.Fprintf(w, "Short link is: http://localhost:8080/%s", shortKey)
}

// redirectHandler redirects short URL to original URL
// counts number of access
func redirecHandler(w http.ResponseWriter, r *http.Request) {
	// remove "/" from path to get short key
	shortKey := r.URL.Path[1:]

	// check if short key exists in database
	data, exists := urlDB[shortKey]

	// return 404 if not found
	if !exists {
		http.NotFound(w, r)
		return
	}

	// increase visit count
	data.Access++

	// print visit count to console
	fmt.Println("Link", shortKey, "has been accessed", data.Access, "times")

	// redirect to original URL
	http.Redirect(w, r, data.OriginalURL, http.StatusFound)
}

func main() {
	// seed random generator
	rand.Seed(time.Now().UnixNano())

	// endpoint to create short URL
	http.HandleFunc("/shorten", shortenHandler)

	// endpoint to redirect short URL
	http.HandleFunc("/", redirecHandler)

	// check server is running
	fmt.Println("The server is running at 8080")

	// start web server
	http.ListenAndServe(":8080", nil)
}
