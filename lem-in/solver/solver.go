package solver

import (
	model "aa/models"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func calculateTurns(numAnts int, combination [][]string) int {
	if len(combination) == 0 {
		return -1
	}

	if numAnts > 100 {
		numAnts = 100
	}

	distribution := distributeAnts(numAnts, combination)

	maxTurns := 0
	for i, path := range combination {
		if distribution[i] == 0 {
			continue
		}

		turnsForPath := (distribution[i] - 1) + (len(path) - 1)
		if turnsForPath > maxTurns {
			maxTurns = turnsForPath
		}
	}
	return maxTurns
}

func FindBestCombination(combinations [][][]string, numAnts int) [][]string {
	if len(combinations) == 0 {
		return nil
	}

	var bestCombo [][]string
	minTurns := -1

	for _, currentCombo := range combinations {
		currentTurns := calculateTurns(numAnts, currentCombo)
		if currentTurns == -1 {
			continue
		}

		if bestCombo == nil || currentTurns < minTurns {
			minTurns = currentTurns
			bestCombo = currentCombo
		}
	}

	return bestCombo
}

func distributeAnts(numAnts int, paths [][]string) []int {
	numPaths := len(paths)
	distribution := make([]int, numPaths)

	pathCosts := make([]int, numPaths)
	for i, path := range paths {
		pathCosts[i] = len(path) - 1
	}

	for ant := 0; ant < numAnts; ant++ {
		bestPathIndex := -1
		minCost := -1

		for i := 0; i < numPaths; i++ {
			if bestPathIndex == -1 || pathCosts[i] < minCost {
				minCost = pathCosts[i]
				bestPathIndex = i
			}
		}

		if bestPathIndex != -1 {
			distribution[bestPathIndex]++
			pathCosts[bestPathIndex]++
		}
	}

	return distribution
}

func SimulateAnts(numAnts int, paths [][]string, start, end string) {
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	antDistribution := distributeAnts(numAnts, paths)
	antsSentOnPath := make([]int, len(paths))

	ants := make(map[int]*model.Ant)

	antsAtEnd := 0
	nextAntID := 1
	turnCount := 0

	for antsAtEnd < numAnts {
		turnCount++
		var turnMoves []string
		occupiedRooms := make(map[string]bool)

		// A. Move ants already on a path.
		antsToMove := []int{}
		for antID := range ants {
			antsToMove = append(antsToMove, antID)
		}

		sort.Slice(antsToMove, func(i, j int) bool {
			return ants[antsToMove[i]].Position > ants[antsToMove[j]].Position
		})

		for _, antID := range antsToMove {
			ant := ants[antID]
			currentPath := paths[ant.PathIndex]
			nextNode := currentPath[ant.Position+1]

			if nextNode != end && occupiedRooms[nextNode] {
				continue
			}

			ant.Position++
			if nextNode != end {
				occupiedRooms[nextNode] = true
			}
			turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", ant.ID, nextNode))

			if nextNode == end {
				antsAtEnd++
				delete(ants, antID)
			}
		}

		// B. Release new ants from the start room based on the distribution plan
		for pathIndex, path := range paths {
			if antsSentOnPath[pathIndex] < antDistribution[pathIndex] {
				nextNode := path[1]
				if !occupiedRooms[nextNode] {
					antID := nextAntID

					ants[antID] = &model.Ant{
						ID:        antID,
						PathIndex: pathIndex,
						Position:  1,
					}

					if nextNode != end {
						occupiedRooms[nextNode] = true
					}
					turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", antID, nextNode))

					if nextNode == end {
						antsAtEnd++
						delete(ants, antID)
					}

					nextAntID++
					antsSentOnPath[pathIndex]++
				}
			}
		}

		if len(turnMoves) > 0 {
			sortLines(turnMoves)
			fmt.Println(strings.Join(turnMoves, " "))
		} else if antsAtEnd < numAnts {
			fmt.Println("ERROR: No moves possible but simulation not finished.")
			break
		}
	}
}

func sortLines(lines []string) {
	sort.Slice(lines, func(i, j int) bool {
		numI, errI := extractNumber(lines[i])
		numJ, errJ := extractNumber(lines[j])

		if errI != nil || errJ != nil {
			return false
		}

		return numI < numJ
	})
}

func extractNumber(s string) (int, error) {
	hyphenIndex := strings.Index(s, "-")
	numStr := s[1:hyphenIndex]
	return strconv.Atoi(numStr)
}
