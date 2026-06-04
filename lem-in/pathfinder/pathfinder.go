package pathfinder

import model "aa/models"

func FindPaths(data model.ParsedData) [][]string {
	var paths [][]string
	queue := [][]string{{data.Start}}

	for len(queue) > 0 {
		currentPath := queue[0]
		queue = queue[1:]

		lastNode := currentPath[len(currentPath)-1]

		if lastNode == data.End {
			paths = append(paths, currentPath)
			continue
		}

		for _, nextNode := range data.Graph[lastNode] {
			if !sliceContains(currentPath, nextNode) {
				newPath := append([]string{}, currentPath...)
				newPath = append(newPath, nextNode)
				queue = append(queue, newPath)
			}
		}
	}
	return paths
}

func sliceContains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func FindNonIntersectingPathCombinations(allPaths [][]string, start, end string) [][][]string {
	var results [][][]string
	backtrack(allPaths, start, end, &results, [][]string{}, make(map[string]bool))
	return results
}

func backtrack(pathsToChooseFrom [][]string, start, end string, results *[][][]string, currentCombination [][]string, usedNodes map[string]bool) {
	if len(currentCombination) > 0 {
		comboCopy := make([][]string, len(currentCombination))
		copy(comboCopy, currentCombination)
		*results = append(*results, comboCopy)
	}

	for i, path := range pathsToChooseFrom {
		isValid := true
		pathUsedNodes := make(map[string]bool)
		for _, node := range path {
			if node != start && node != end && usedNodes[node] {
				isValid = false
				break
			}
			pathUsedNodes[node] = true
		}

		if isValid {
			remainingPaths := pathsToChooseFrom[i+1:]
			newUsedNodes := make(map[string]bool)
			for k, v := range usedNodes {
				newUsedNodes[k] = v
			}
			for k, v := range pathUsedNodes {
				newUsedNodes[k] = v
			}

			newCombination := append(currentCombination, path)
			backtrack(remainingPaths, start, end, results, newCombination, newUsedNodes)
		}
	}
}
