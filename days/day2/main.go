package main

import (
	"fmt"
	"os"
	"slices"
)

const pattern =  "roygbv"

func main() {
	data, err := os.ReadFile("days/day2/data.txt")
	if err != nil {
		fmt.Println(err)
	}
	
	path := string(data)
	distance1 := getDistance(path)
	furthestPath := getfurthestPath(path)
	distance2 := getDistance(furthestPath)
	fmt.Printf("part one distance: %d\n", distance1)
	fmt.Printf("part two distance: %d\n", distance2)
}

func getDistance(path string) int{
	cur := 0
	distance := 0
	patternIndex := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v':5}
	for _,next := range path {
		if patternIndex[next] > cur {
			distance += patternIndex[next] - cur
		} else {
			distance += patternIndex[next] - cur + 6
		}
		cur = patternIndex[next]
	}
	
	return distance
}

func getfurthestPath(path string) string{
	r := []rune(path)
	slices.SortFunc(r, func(a, b rune) int {
		return compPath(b, a)
	})

	return string(r)
}


func compPath(a , b rune) int {
	sortingMap := map[rune]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v':5}
	if sortingMap[a] > sortingMap[b] {
		return 1
	} else if sortingMap[a] < sortingMap[b] {
		return -1
	} else {
		return 0
	}
}

