package handlers

import (
	"fmt"
	"net/http"
	"os"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fmt.Println("400 - Bad Request: wrong method on /home")
		http.Error(w, "Invalid request method", http.StatusBadRequest)
		return
	}

	//w.WriteHeader(http.StatusOK)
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
