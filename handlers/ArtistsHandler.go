package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"time"

	"main/models"
	"net/http"
)

type Response struct {
	id      int             `json:"id"`
	artists []models.Artist `json:"name"`
}

var artists []models.Artist

func ArtistsHandler(w http.ResponseWriter, r *http.Request) {

	//parse the API
	/* 	response, apiErr := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	   	/* fmt.Println(response.Body)
	   	if apiErr != nil {
	   		fmt.Println("500 - Internal Server Error (template error):", apiErr)
	   		ErrorPageHandler(w, http.StatusInternalServerError, "500 - Error Parsing APPI")
	   	}
	   	responseData, err := ioutil.ReadAll(response.Body)
	   	if err != nil {
	   		log.Fatal(err)
	   	}
	   	fmt.Println(string(responseData))

	   	var responseObject Response
	   	json.Unmarshal(responseData, &responseObject)

	   	fmt.Println(responseObject.artists)
	   	fmt.Println(len(responseObject.artists)) */
	/* var artistsData Artist */
	/* artists := Artist{
		Name: "sdd",
	}
	*/
	// Make GET request
	if artists == nil {
		url := "https://groupietrackers.herokuapp.com/api/artists"

		client := &http.Client{
			Timeout: 20 * time.Second, // timeout after 2 sec
		}
		resp, err := http.NewRequest(http.MethodGet, url, nil)
		/* resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
		if err != nil {
			fmt.Println("Error making request:", err)
			return
		}
		defer resp.Body.Close()

		// Check status code
		if resp.StatusCode != http.StatusOK {
			fmt.Printf("Error: received status code %d\n", resp.StatusCode)
			return
		} */
		//config -- from a YT vid
		resp.Header.Set("User-Agent", "Groupie Tracker Task")
		res, clientError := client.Do(resp)
		if clientError != nil {
			log.Fatal(clientError)
			return
		}
		if res.Body != nil {
			defer res.Body.Close()
		}
		// Read response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return
		}

		// Parse JSON into slice of Artists

		err = json.Unmarshal(body, &artists)
		fmt.Println(artists[3])
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return
		}

		// Print results
		fmt.Printf("Successfully fetched %d artists\n\n", len(artists))

		/* for _, artist := range artists {
			fmt.Printf("Artist #%d:\n", artist.ID)
			fmt.Printf("  Name: %s\n", artist.Name)
			fmt.Printf("  Members: %v\n", artist.Members)

			fmt.Println()
		} */
		w.Header().Set("Content-Type", "application/json")
		/* ApiData.Artists = artists */

		json.NewEncoder(w).Encode(artists)
	}
	return

}
