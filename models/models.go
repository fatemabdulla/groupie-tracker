package models

type APIdata struct {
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
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	ImageURL    string   `json:"imageUrl"`
	ActiveSince int      `json:"activeSince"`
	Members     []string `json:"members"`
}
