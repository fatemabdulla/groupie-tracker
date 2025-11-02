package models

type APIdata struct {
	IsError   bool
	Locations []Location
	Artists   []Artist
}
type Location struct {
	ID       int    `json:"id"`
	Venue    string `json:"venue"`
	City     string `json:"city"`
	Capacity int    `json:"capacity"`
}

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type LocationsResponse struct {
	Locations []string `json:"locations"`
}

type DatesResponse struct {
	Dates []string `json:"dates"`
}

type RelationsResponse struct {
	DatesLocations map[string][]string `json:"datesLocations"`
}
