package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"cmp"
)

func main() {
	frequencyMap := make(map[int]int)
	data, err := os.ReadFile("days/day1/data.txt")
	if err != nil {
		fmt.Println(err)
	}
	nums, err := dataToIntSlice(data)
	if err != nil {
		fmt.Println(err)
	}
	for _, num := range nums {
		if _, ok := frequencyMap[num]; !ok {
			frequencyMap[num] = 1
		}
		frequencyMap[num]++
	}
	maxs := findMaxs(frequencyMap)
	if err != nil {
		fmt.Println(err)
	}
	mins := findMins(frequencyMap)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(maxs)
	fmt.Printf("part one: %d\n", maxs[0]*maxs[1]*maxs[2])
	fmt.Println(mins)
	fmt.Printf("part two: %d\n", mins[0]*mins[1]*mins[2])
}

func dataToIntSlice(data []byte) ([]int, error) {
	var temp []string
	var final []int
	var s string
	var num int
	i := 0
	for _, b := range data {
		if i == 0 {
			s = string(b)
			i++
		} else if i < 3 {
			s += string(b)
			i++
		} else {
			temp = append(temp, s)
			i = 0
			num, _ = strconv.Atoi(s)
			final = append(final, num)
		}
		
	}
	return final, nil
}

func findMaxs(freq map[int]int) []int {
	pairs := make([][2]int, 0, len(freq))
	for k, v := range freq {
		pairs = append(pairs, [2]int{k, v})
	}
	slices.SortFunc(pairs, func(a, b [2]int) int {
		return cmp.Compare(b[1], a[1])
	})
	return []int{pairs[0][0], pairs[1][0], pairs[2][0]}
}

func findMins(freq map[int]int) []int {
	pairs := make([][2]int, 0, len(freq))
	for k, v := range freq {
		pairs = append(pairs, [2]int{k, v})
	}
	slices.SortFunc(pairs, func(a, b [2]int) int {
		return cmp.Compare(a[1], b[1])
	})
	return []int{pairs[0][0], pairs[1][0], pairs[2][0]}
}

