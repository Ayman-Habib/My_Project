package main

import (
	"aa/parser"
	"aa/pathfinder"
	"aa/solver"

	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <file_path>")
		return
	}

	filePath := fmt.Sprintf("%s/%s","examples",os.Args[1])
	lines, err := parser.ReadFileLines(filePath)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	data, err := parser.ParseFileContent(lines)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	allPaths := pathfinder.FindPaths(data)
	if len(allPaths) == 0 {
		fmt.Println("ERROR: no paths found between start and end rooms.")
		return
	}

	nonIntersectingCombinations := pathfinder.FindNonIntersectingPathCombinations(allPaths, data.Start, data.End)
	if len(nonIntersectingCombinations) == 0 {
		fmt.Println("ERROR: no non-intersecting path combinations found.")
		return
	}

	bestCombination := solver.FindBestCombination(nonIntersectingCombinations, data.NumAnts)

	if bestCombination == nil {
		fmt.Println("ERROR: no best combination could be determined.")
		return
	}

	//prints the example.txt
	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println()

	solver.SimulateAnts(data.NumAnts, bestCombination, data.Start, data.End)
}
