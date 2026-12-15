package main

import(
	"os"
	"fmt"
)

const pattern =  "roygbv"

func main() {
	data, err := os.ReadFile("days/day2/data.txt")
	if err != nil {
		fmt.Println(err)
	}
	
	path := string(data)
	patternIndex := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v':5}
	cur := 0
	distance := 0

	for _,next := range path {
		if patternIndex[next] > cur {
			distance += patternIndex[next] - cur
		} else {
			distance += patternIndex[next] - cur + 6
		}
		cur = patternIndex[next]
	}

	fmt.Printf("distance: %d", distance)
}