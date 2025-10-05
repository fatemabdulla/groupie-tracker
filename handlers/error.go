package handlers

import (
	"fmt"
	"net/http"
)

func ErrorPageHandler(w http.ResponseWriter, statusCode int, message string) {
	fmt.Printf("Error %d: %s\n", statusCode, message)

	var tmplName string
	switch statusCode {
	case http.StatusBadRequest:
		tmplName = "400.html"
	case http.StatusNotFound:
		tmplName = "404.html"
	case http.StatusInternalServerError:
		tmplName = "500.html"
	default:
		tmplName = "error.html"
	}

	err := tpl.ExecuteTemplate(w, tmplName, nil)
	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
	}
}
