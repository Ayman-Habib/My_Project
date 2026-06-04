package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"groupie/models"
)

var tpl *template.Template

func InitTemplates() {
	tpl = template.Must(template.ParseGlob("templates/*.html"))
}

func renderError(w http.ResponseWriter, statusCode int, statusText string) {
	w.WriteHeader(statusCode)
	data := struct {
		StatusCode int
		StatusText string
	}{
		StatusCode: statusCode,
		StatusText: statusText,
	}
	err := tpl.ExecuteTemplate(w, "error.html", data)
	if err != nil {
		log.Printf("could not execute error template: %v", err)
		http.Error(w, "Internal Server Error: Could not load error page.", http.StatusInternalServerError)
	}
}

func HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "Page Not Found")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := tpl.ExecuteTemplate(w, "index.html", models.ArtistsData)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		renderError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}

func ArtistDetailsHandler(w http.ResponseWriter, r *http.Request) {
	pathSegments := strings.Split(r.URL.Path, "/")
	if len(pathSegments) != 3 || pathSegments[2] == "" {
		renderError(w, http.StatusBadRequest, "Bad Request: Artist ID missing")
		return
	}
	idStr := pathSegments[2]

	artistID, err := strconv.Atoi(idStr)
	if err != nil {
		renderError(w, http.StatusBadRequest, "Bad Request: Invalid Artist ID")
		return
	}

	var selectedArtist models.Artist
	found := false
	for _, artist := range models.ArtistsData {
		if artist.ID == artistID {
			selectedArtist = artist
			found = true
			break
		}
	}

	if !found {
		log.Printf("Artist with ID %d not found in the data.", artistID)
		renderError(w, http.StatusNotFound, "Artist Not Found")
		return
	}

	var selectedRelation models.Relation
	if selectedArtist.Relations != "" {
		client := &http.Client{Timeout: 5 * time.Second}
		relationResp, err := client.Get(selectedArtist.Relations)
		if err != nil {
			log.Printf("Error fetching relations for artist %d from %s: %v", artistID, selectedArtist.Relations, err)
			renderError(w, http.StatusInternalServerError, "Internal Server Error: Could not fetch artist relations")
			return
		}
		defer relationResp.Body.Close()

		if relationResp.StatusCode != http.StatusOK {
			log.Printf("API returned non-OK status for relations of artist %d (%s): %d", artistID, selectedArtist.Relations, relationResp.StatusCode)
			renderError(w, http.StatusInternalServerError, fmt.Sprintf("Internal Server Error: Relation API returned status %d", relationResp.StatusCode))
			return
		}

		err = json.NewDecoder(relationResp.Body).Decode(&selectedRelation)
		if err != nil {
			log.Printf("Error decoding relations data for artist %d from %s: %v", artistID, selectedArtist.Relations, err)
			renderError(w, http.StatusInternalServerError, "Internal Server Error: Could not decode artist relations")
			return
		}
	} else {
		log.Printf("Artist ID %d has no relations URL.", artistID)
	}

	data := models.ArtistDetailData{
		Artist:   selectedArtist,
		Relation: selectedRelation,
	}

	err = tpl.ExecuteTemplate(w, "artist_details.html", data)
	if err != nil {
		log.Printf("Artist details template execution error: %v", err)
		renderError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}
