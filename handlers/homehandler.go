package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

/*
	{
	   "id": 1,
	   "image": "https://groupietrackers.herokuapp.com/api/images/queen.jpeg",
	   "name": "Queen",
	   "members": [
	     "Freddie Mercury",
	     "Brian May",
	     "John Daecon",
	     "Roger Meddows-Taylor",
	     "Mike Grose",
	     "Barry Mitchell",
	     "Doug Fogie"
	   ],
	   "creationDate": 1970,
	   "firstAlbum": "14-12-1973",
	   "locations": "https://groupietrackers.herokuapp.com/api/locations/1",
	   "concertDates": "https://groupietrackers.herokuapp.com/api/dates/1",
	   "relations": "https://groupietrackers.herokuapp.com/api/relation/1"
	 },
*/
type locData struct {
	id     int `json:"id"`
	imgUrl string `json:"image"`
}

/* type Response struct {
	Name    string   `json:"name"`
	Artists []Artist `json:"artists_entries"`
} */

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fmt.Println("400 - Bad Request: wrong method on /home")
		http.Error(w, "Invalid request method", http.StatusBadRequest)
		return
	}


	//parse the API
	response, apiErr := http.Get("https://groupietrackers.herokuapp.com/api/locations")
	fmt.Println(response)
	if apiErr != nil {
		fmt.Println("500 - Internal Server Error (template error):", apiErr)
		ErrorPageHandler(w, http.StatusInternalServerError, "500 - Error Parsing APPI")
	}
	var locationsData locData
	json.Unmarshal(response, &locationsData)





	//to see if index.html exists and its not removed/renamed!
	if _, err := os.Stat("./templates/index.html"); err == nil {
		// index.html exists
		err := tpl.ExecuteTemplate(w, "index.html", nil)
		if err != nil {
			fmt.Println("500 - Internal Server Error (template error):", err)
			ErrorPageHandler(w, http.StatusInternalServerError, "500 - Internal Server Error")
		}
	} else {
		ErrorPageHandler(w, http.StatusInternalServerError, "Could not find Index.html")
	}

}
