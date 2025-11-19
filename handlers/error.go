package handlers

import (
	"fmt"
	"net/http"
)

type err struct {
	Code     int
	ErrorMsg string
}

func ErrorPageHandler(w http.ResponseWriter, statusCode int, message string) {
	fmt.Printf("Error %d: %s\n", statusCode, message)
	errObj := err{
		Code: statusCode, ErrorMsg: message,
	}
	w.WriteHeader(statusCode)

	err := tpl.ExecuteTemplate(w, "error.html", errObj)
	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
	}
}
