package main

import(
	"os"
	"fmt"
	"bufio"
)
func main() {
	var forestGrid [][]rune
	numSquares := 0
	
	f, err := os.Open("days/day3/data.txt")
	if err != nil {
		fmt.Print(err)
	}
	defer f.Close()
	
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		forestGrid = append(forestGrid, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		fmt.Print(err)
	}
	
	for x, rows := range forestGrid {
		for y, r := range rows {
			if r == '#' {
				numSquares += squareFinder(forestGrid, x, y)
			}
		}
	}

	fmt.Printf("part one : %d", numSquares)
}


func squareFinder(grid [][]rune, posX int, posY int) int{
	count := 0
	for x := posX + 1; x < len(grid); x++{
		if grid[x][posY] != '#'{
			continue
		}
		dim := x - posX
		if posY+dim > len(grid) - 1 {
			continue
		}
		if grid[x][posY+dim] != '#'{
			continue
		}
		if grid[posX][posY+dim] != '#'{
			continue
		}
		count++
	}
	
	return count
}