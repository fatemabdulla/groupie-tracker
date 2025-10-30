package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"main/models"
)


func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/artist/")
	artistID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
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
		http.NotFound(w, r)
		return
	}

	resp, _ := http.Get(artist.Relations)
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
