package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func read_id_counts() map[int]int {
	lines, err := os.ReadFile("../01.prod.txt")
	if err != nil {
		panic(err)
	}

	id_counts := make(map[int]int)
	for _, line := range strings.Fields(string(lines)) {
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		id_counts[id]++
	}

	return id_counts
}

func product(ids []int) int {
	p := 1
	for _, id := range ids {
		p *= id
	}
	return p
}

func problem01() {
	id_counts := read_id_counts()
	ids := slices.Collect(maps.Keys(id_counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(id_counts[b], id_counts[a])
	})

	fmt.Println("Problem 01:")
	fmt.Printf("%d\n", product(ids[:3]))
	fmt.Printf("%d\n", product(ids[len(ids)-3:]))
}
