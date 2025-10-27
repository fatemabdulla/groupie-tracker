package handlers

import (
	"fmt"
	"net/http"
	"strings"
)

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		id := strings.TrimPrefix(r.URL.Path, "/artist/")
		fmt.Println(id)
		tpl.ExecuteTemplate(w,"artist.html",nil)
		/* for _, item := range tasks {
			if item.ID == id {
				json.NewEncoder(w).Encode(item)
				return
			}
		} */
		http.Error(w, "Task not found", http.StatusNotFound)
	default:
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}
}
