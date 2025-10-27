package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"main/handlers"
	"main/models"
	"net/http"
	"os"
	"time"
)

var tpl *template.Template
var ApiData *models.APIdata

func init() {

	ApiData = &models.APIdata{}
	var err error
	ApiData.Artists, err = getAllArtists()
	if err != nil {
		log.Printf("Failed to fetch data: %v", err)
	}
}

func main() {
	var err error
	tpl, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Error parsing templates:", err)
	}

	// pass template reference to handlers
	handlers.SetTemplates(tpl)
	SetApiData(ApiData)

	// tell go to serve the /static folder (for CSS to apply)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			handlers.ErrorPageHandler(w, http.StatusNotFound, "404 - Not Found: "+r.URL.Path)
			return
		}
		handlers.HomeHandler(w, r, ApiData) //pass ApiData object that has an [] with all the artists
	})

	http.HandleFunc("/artist/", handlers.ArtistHandler)
	http.HandleFunc("/artists", handlers.ArtistsHandler)

	fmt.Println("\033[32m" + time.Now().Format(time.RFC822) + " Server starting on :8080" + "\033[0m")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
		os.Exit(1)
	}
}

func getAllArtists() ([]models.Artist, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received status code %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	// parse JSON into slice of Artists
	var artists []models.Artist
	err = json.Unmarshal(body, &artists)
	if err != nil {
		return nil, fmt.Errorf("error parsing JSON: %w", err)
	}

	/* 	fmt.Printf("Successfully fetched %d artists\n", len(artists)) */
	return artists, nil
}
