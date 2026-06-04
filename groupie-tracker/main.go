package main

import (
    "log"
    "net/http"

	"groupie/utils"
    "groupie/handlers"
)

func main() {
    fs := http.FileServer(http.Dir("./static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    err := utils.FetchArtistsData()
    if err != nil {
        log.Fatalf("Error fetching artist data: %v", err)
    }

    http.HandleFunc("/", handlers.HomePage)
    http.HandleFunc("/artist/", handlers.ArtistDetailsHandler)

    log.Println("Server starting on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}