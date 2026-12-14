package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	frequencyMap := make(map[string]int)
	data, err := os.ReadFile("data/day1.txt")
	if err != nil {
		fmt.Print(err)
	}
	nums, err := dataToStringSlice(data)
	if err != nil {
		fmt.Print(err)
	}
	for _, num := range nums {
		if _, ok := frequencyMap[num]; !ok {
			frequencyMap[num] = 1
		}
		frequencyMap[num]++
	}
	maxs, err := findMaxs(frequencyMap)
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print(maxs[0] * maxs[1] * maxs[2])
}

func dataToStringSlice(data []byte) ([]string, error) {
	var numSlice []string
	var num string
	i := 0
	for _, b := range data {
		if i == 0 {
			num = string(b)
			i++
		} else if i < 3 {
			num += string(b)
			i++
		} else {
			numSlice = append(numSlice, num)
			i = 0
		}
	}
	return numSlice, nil
}

func findMaxs(freq map[string]int) ([3]int, error) {
	maxs := []int{0, 0, 0}
	keysmax := [3]string{}
	keyI := [3]int{}
	for k, v := range freq {
		if v > maxs[0] {
			maxs[0] = v
			keysmax[0] = k
		} else if v > maxs[1] {
			maxs[1] = v
			keysmax[1] = k
		} else if v > maxs[2] {
			maxs[2] = v
			keysmax[2] = k
		}
	}
	for i := range keysmax {
		num, err := strconv.Atoi(keysmax[i])
		if err != nil {
			return [3]int{}, err
		}
		keyI[i] = num
	}

	return keyI, nil
}
