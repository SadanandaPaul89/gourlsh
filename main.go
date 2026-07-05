package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"orginal_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}

var urlDB = make(map[string]URL)

func GenerateShortURL(ORGURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(ORGURL)) //original url string to byte array
	// fmt.Println("Hasher:", hasher)
	data := hasher.Sum(nil)
	hash := hex.EncodeToString(data)
	// fmt.Println("Hasher Data :", hash)
	// fmt.Println("shorten url :", hash[:8])
	return hash[:8]
}

func createUrl(originalURL string) string {
	shortURL := GenerateShortURL(originalURL)
	id := shortURL // Generate a unique ID for the URL (you can use a UUID or any other method)
	urlDB[id] = URL{
		ID:           id,
		OriginalURL:  originalURL,
		ShortURL:     shortURL,
		CreationDate: time.Now(),
	}
	return shortURL
}

func getURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if !ok {
		return URL{}, errors.New("URL Not found")
	}
	return url, nil
}

func RootPageUrl(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the URL Shortener Service!\n")
}

func ShortUrlHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	shortURL_ := createUrl(data.URL)
	// fmt.Fprintf(w, shortURL)
	response := struct {
		ShortUrlID string `json:"short_url"`
		FinalUrl   string `json:"final_url"`
	}{ShortUrlID: shortURL_,
		FinalUrl: "https://" + r.Host + "/short/" + shortURL_}
	w.Header().Set("Content-Type", "application/json")
	errorss := json.NewEncoder(w).Encode(response)
	if errorss != nil {
		http.Error(w, "Failed to encode response", http.StatusBadRequest)
	}

}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/short/"):] // Extract the ID from the URL path
	url, err := getURL(id)
	if err != nil {
		http.Error(w, "Url Not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func main() {
	// fmt.Println("Starting URL Shortner ...")
	// OR := "https://www.example.com"
	// GenerateShortURL(OR)

	//Register the handle functions to handle all requests to the root path

	http.HandleFunc("/", RootPageUrl)
	http.HandleFunc("/r", ShortUrlHandler)
	http.HandleFunc("/short/", redirectHandler)

	//Starting Server
	fmt.Println("Starting Server at port 8080 ...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
