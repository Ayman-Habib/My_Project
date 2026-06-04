package utils 

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"

    "groupie/models" 
)

func FetchArtistsData() error {
    apiURL := "https://groupietrackers.herokuapp.com/api/artists"
    client := &http.Client{Timeout: 10 * time.Second}

    resp, err := client.Get(apiURL)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        log.Printf("API returned non-OK status: %d", resp.StatusCode)
        return fmt.Errorf("API returned non-OK status: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
    }

    err = json.NewDecoder(resp.Body).Decode(&models.ArtistsData)
    if err != nil {
        return err
    }
    log.Printf("Successfully fetched %d artists.", len(models.ArtistsData))
    return nil
}