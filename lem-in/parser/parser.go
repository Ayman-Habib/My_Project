package parser

import (
	"aa/models"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFileLines(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return lines, nil
}

func ParseFileContent(lines []string) (model.ParsedData, error) {
	var data model.ParsedData
	data.Graph = make(model.Graph)
	data.FileLines = lines
	var startFound, endFound bool

	if len(lines) == 0 {
		return model.ParsedData{}, fmt.Errorf("ERROR: invalid data format, empty file")
	}
	numAnts, err := strconv.Atoi(lines[0])
	if err != nil || numAnts <= 0 {
		return model.ParsedData{}, fmt.Errorf("ERROR: invalid data format, invalid number of Ants")
	}
	data.NumAnts = numAnts

	for i := 1; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "#") && line != "##start" && line != "##end" || line == "" {
			continue
		}

		if line == "##start" {
			if i+1 < len(lines) {
				nextRoomLine := i + 1
				for nextRoomLine < len(lines) && strings.HasPrefix(lines[nextRoomLine], "#") {
					nextRoomLine++
				}
				if nextRoomLine < len(lines) {
					data.Start = strings.Split(lines[nextRoomLine], " ")[0]
					startFound = true
					i = nextRoomLine
				}
			}
			continue
		}
		if line == "##end" {
			if i+1 < len(lines) {
				nextRoomLine := i + 1
				for nextRoomLine < len(lines) && strings.HasPrefix(lines[nextRoomLine], "#") {
					nextRoomLine++
				}
				if nextRoomLine < len(lines) {
					data.End = strings.Split(lines[nextRoomLine], " ")[0]
					endFound = true
					i = nextRoomLine
				}
			}
			continue
		}

		if strings.Contains(line, "-") {
			nodes := strings.Split(line, "-")
			if len(nodes) == 2 {
				nodeA, nodeB := nodes[0], nodes[1]
				data.Graph[nodeA] = append(data.Graph[nodeA], nodeB)
				data.Graph[nodeB] = append(data.Graph[nodeB], nodeA)
			}
		}
	}

	if !startFound || !endFound {
		return model.ParsedData{}, fmt.Errorf("ERROR: invalid data format, no start or end room found")
	}
	if data.Start == data.End {
		return model.ParsedData{}, fmt.Errorf("ERROR: invalid data format, start and end rooms are the same")
	}
	if _, ok := data.Graph[data.Start]; !ok {
		return model.ParsedData{}, fmt.Errorf("ERROR: start room has no links")
	}
	if _, ok := data.Graph[data.End]; !ok {
		return model.ParsedData{}, fmt.Errorf("ERROR: end room has no links")
	}

	return data, nil
}
