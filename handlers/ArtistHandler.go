package handlers

import (
	"encoding/json"
	"main/models"
	"net/http"
	"strconv"
	"strings"
)

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/artist/")
	if id == "" {
		ErrorPageHandler(w, http.StatusBadRequest, "Please Enter a valid Path. Example: /artist/3")
		return
	}
	artistID, err := strconv.Atoi(id)
	if id == "0" {
		ErrorPageHandler(w, http.StatusBadRequest, "Zero Is An Invalid Artist ID. Example: /artist/3")
		return
	}
	if err != nil {
		ErrorPageHandler(w, http.StatusBadRequest, "Invalid Artist Request. Example: /artist/3")
		//http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}

	var artist models.Artist
	for _, a := range ApiData.Artists {
		if a.ID == artistID {
			artist = a
			break
		}
	}

	if artist.ID == 0 {
		ErrorPageHandler(w, http.StatusBadRequest, "No artist with ID: "+string(id))
		return
	}

	resp, respErr := http.Get(artist.Relations)
	if respErr != nil {
		ErrorPageHandler(w, http.StatusInternalServerError, "An Error Occurred In Relations.")

	}
	defer resp.Body.Close()

	var rel models.RelationsResponse
	json.NewDecoder(resp.Body).Decode(&rel)

	data := struct {
		Artist   models.Artist
		Concerts map[string][]string
	}{
		Artist:   artist,
		Concerts: rel.DatesLocations,
	}

	tpl.ExecuteTemplate(w, "artist.html", data)
}

/*
func getArtistsCount() int {
	ArtistCount := 0
	for _, ar := range ApiData.Artists {
		ArtistCount++
		fmt.Println("\n", ArtistCount,ar,"\n")
	}
	return ArtistCount

} */
