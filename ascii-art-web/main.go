package main

import (
	"asciiweb/functions"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"slices"
	"strings"
)

type PageData struct {
	TextResult template.HTML
	SelectFont string
	Error      string
}

func cleanInputForAscii(input string) string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	return input
}

func serveCombinedFormPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := PageData{}

	tmpl, err := template.ParseFiles("./static/index.html")
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		http.Error(w, "Error loading form page template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Error rendering form page", http.StatusInternalServerError)
	}
}

func processCombinedForm(w http.ResponseWriter, r *http.Request) {
	data := PageData{}

	tmpl, err := template.ParseFiles("./static/index.html")
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		http.Error(w, "Error loading form page template", http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("Processing combined form submission")

	if err := r.ParseForm(); err != nil {
		log.Printf("ParseForm() error: %v", err)
		data.Error = "Failed to parse form data."
		tmpl.Execute(w, data)
		return
	}

	message := r.FormValue("message")
	font := r.FormValue("font")

	message = cleanInputForAscii(message)

	if message == "" {
		data.Error = "Message cannot be empty."
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, data)
		return
	}

	if font == "" {
		data.Error = "select a font style."
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, data)
		return
	}

	if !functions.IsASCII(message) {
		data.Error = "Your message contains characters outside the allowed printable ASCII range (32-126)"
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, data)
		return
	}

	allowedFonts := []string{"standard", "shadow", "thinkertoy"}
	if !slices.Contains(allowedFonts, font) {
		log.Printf("Attempted to use invalid font: %s from %s", font, r.RemoteAddr)
		data.Error = "Invalid font style selected."
		tmpl.Execute(w, data)
		return
	}

	processedMessageOutput := functions.Ascii(message, font)

	data.TextResult = template.HTML("<pre>" + template.HTMLEscapeString(processedMessageOutput) + "</pre>")
	data.SelectFont = fmt.Sprint(font)

	log.Printf("Valid submission from %s. Message: %q, Font: %q", r.RemoteAddr, message, font)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Error rendering results page", http.StatusInternalServerError)
	}
}

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", serveCombinedFormPage)
	http.HandleFunc("/process-combined-form", processCombinedForm)

	fmt.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
