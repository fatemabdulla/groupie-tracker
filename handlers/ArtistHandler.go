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
	if id == "" {
		ErrorPageHandler(w , http.StatusBadRequest ,"Please Enter a valid Path")
		return
	}
	artistID, err := strconv.Atoi(id)
	if artistID ==0  {
		ErrorPageHandler(w , http.StatusBadRequest ,"Zero Is An Invalid Artist ID")
		return
	}
	if err != nil {
		ErrorPageHandler(w , http.StatusBadRequest ,"Invalid Artist Request")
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
		http.NotFound(w, r)
		return
	}

	resp, respErr:= http.Get(artist.Relations)
	if respErr != nil {
		ErrorPageHandler(w , http.StatusInternalServerError ,"An Error Occurred In Relations.")
		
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
