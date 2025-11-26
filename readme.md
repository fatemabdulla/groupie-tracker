# Groupie-tracker
Groupie Tracker is a small go application that mainly fetches data from the following API.
```
https://groupietrackers.herokuapp.com/api/artists
```
Groupie Tracker displays information about the following entities:

- Bands
- Band members (if any)
- Concert dates
- Concerts Locations



## Pre-Requirements
- Go 1.20 or newer.
- Internet connection

## Cloning The Repo
follow the following commands:
```bash 
git clone <repository-url>
go run .
```

Once the server starts, visit `http://localhost:8080` in your preferred browser.


## Project demo
### home page
Displays the name of the project with a video playing at the background.
![demo](demo/demo-hp.png)



### main section of the home page.

Displays the number of bands extracted (fetched) from the API with individual card for every band. 
![demo](demo/demo-hp-main.png)



### Individual Band Page
Displays other data about artists fetched from related API.
![demo](demo/demo-artist.png)
