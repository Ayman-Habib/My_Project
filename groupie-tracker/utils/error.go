package utils

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"groupie/models"
)

func RenderErrorPage(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	tmpl, err := template.ParseFiles("./static/error.html")
	if err != nil {
		log.Printf("Template parsing error for error.html: %v", err)
		http.Error(w, "Internal Server Error: Could not load error page.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	data := models.ErrorPageData{
		StatusCode: statusCode,
		Message:    message,
	}

	if err := tmpl.Execute(w, data)
	err != nil {
		log.Printf("Template execution error for error.html (status %d, message '%s'): %v", statusCode, message, err)
		http.Error(w, fmt.Sprintf("Error rendering page: %s", message), statusCode)
	}
}
