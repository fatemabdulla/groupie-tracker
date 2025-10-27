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
)

var tpl *template.Template
var ApiData *models.APIdata

func main() {
	var err error

	// load all templates
	tpl, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Error parsing templates:", err)
	}

	// pass template reference to handlers
	handlers.SetTemplates(tpl)
	SetApiData(ApiData)
	var ApiErr error


	_, ApiErr = getAllArtists()

	if ApiErr != nil {
		fmt.Printf("    >", ApiErr)
	}

	// serve static files (css, js, images) from ./static folder
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// web app routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/home":
			handlers.HomeHandler(w, r, ApiData)
		default:
			handlers.ErrorPageHandler(w, http.StatusNotFound, "404 - Not Found: "+r.URL.Path)
		}
	})
	http.HandleFunc("/artist/", handlers.ArtistHandler)
	http.HandleFunc("/artists", handlers.ArtistsHandler)

	log.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", nil)
}

func getAllArtists() ([]models.Artist, error) {

	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		fmt.Println("Error making request:", err)
		return nil, fmt.Errorf("Fix Later")

	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: received status code %d\n", resp.StatusCode)
		return nil, fmt.Errorf("Fix Later")
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return nil, fmt.Errorf("Fix Later")
	}

	// Parse JSON into slice of Artists
	var artists []models.Artist
	err = json.Unmarshal(body, &artists)
	fmt.Println(artists[3])
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return nil, fmt.Errorf("Fix Later")
	}

	// Print results
	fmt.Printf("Successfully fetched %d artists\n\n", len(artists))
	var artistsArr []models.Artist
	for _, artist := range artists {
		ApiData.Artists = append(ApiData.Artists, artist)
		/* artistsArr = append(artistsArr, artist) */
	}

	return artistsArr, nil

}
