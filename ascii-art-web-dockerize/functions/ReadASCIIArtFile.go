package functions

import (
	"bufio"
	"os"
)

type ASCIIArt []string

func ReadASCIIArtFile(filename string) ([]ASCIIArt, error) {
	filename = "functions/" + filename + ".txt"
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var arts []ASCIIArt
	var currentArt ASCIIArt
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(currentArt) > 0 {
				arts = append(arts, currentArt)
				currentArt = ASCIIArt{}
			}
		} else {
			currentArt = append(currentArt, line)
		}
	}
	if len(currentArt) > 0 {
		arts = append(arts, currentArt)
	}
	return arts, scanner.Err()
}
