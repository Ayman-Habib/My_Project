package model

type Graph map[string][]string

type ParsedData struct {
	NumAnts    int
	Start, End string
	Graph      Graph
	FileLines  []string
}

type Ant struct {
	ID        int
	PathIndex int
	Position  int
}