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
	"groupie/utils"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		utils.RenderErrorPage(w, r, http.StatusNotFound, "Page Not Found")
		return
	}

	tmpl, err := template.ParseFiles("./static/index.html")
	if err != nil {
		log.Printf("Template parsing error: %v", err)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err = tmpl.Execute(w, models.ArtistsData)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}

func ArtistDetailsHandler(w http.ResponseWriter, r *http.Request) {
	pathSegments := strings.Split(r.URL.Path, "/")

	if len(pathSegments) != 3 || pathSegments[2] == "" {
		utils.RenderErrorPage(w, r, http.StatusBadRequest, "Bad Request: Artist ID missing")
		return
	}
	idStr := pathSegments[2]

	artistID, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RenderErrorPage(w, r, http.StatusBadRequest, "Bad Request: Invalid Artist ID")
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
		utils.RenderErrorPage(w, r, http.StatusNotFound, "Artist Not Found")
		return
	}

	var selectedRelation models.Relation
	client := &http.Client{Timeout: 5 * time.Second}
	relationResp, err := client.Get(selectedArtist.Relations)
	if err != nil {
		log.Printf("Error fetching relations for artist %d from %s: %v", artistID, selectedArtist.Relations, err)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, "Internal Server Error: Could not fetch artist relations")
		return
	}
	defer relationResp.Body.Close()

	if relationResp.StatusCode != http.StatusOK {
		log.Printf("API returned non-OK status for relations of artist %d (%s): %d", artistID, selectedArtist.Relations, relationResp.StatusCode)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, fmt.Sprintf("Internal Server Error: Relation API returned status %d", relationResp.StatusCode))
		return
	}
	err = json.NewDecoder(relationResp.Body).Decode(&selectedRelation)
	if err != nil {
		log.Printf("Error decoding relations data for artist %d from %s: %v", artistID, selectedArtist.Relations, err)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, "Internal Server Error: Could not decode artist relations")
		return
	}

	data := models.ArtistDetailData{
		Artist:   selectedArtist,
		Relation: selectedRelation,
	}

	tmpl, err := template.ParseFiles("static/artist_details.html")
	if err != nil {
		log.Printf("Artist details template parsing error: %v", err)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Printf("Artist details template execution error: %v", err)
		utils.RenderErrorPage(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}
