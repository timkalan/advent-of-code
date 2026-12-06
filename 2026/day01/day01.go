package day01

import (
	"sort"
	"strconv"
)

func Part1(input []string) (int, error) {
	return solveDay01(input, false)
}

func Part2(input []string) (int, error) {
	return solveDay01(input, true)
}

func solveDay01(input []string, asc bool) (int, error) {
	counts := make(map[int]int, len(input))

	for _, line := range input {
		key, err := strconv.Atoi(line)
		if err != nil {
			return 0, err
		}
		_, ok := counts[key]
		if !ok {
			counts[key] = 1
		} else {
			counts[key] += 1
		}
	}

	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		if asc {
			return counts[keys[i]] < counts[keys[j]]
		} else {
			return counts[keys[i]] > counts[keys[j]]
		}
	})

	return keys[0] * keys[1] * keys[2], nil
}
