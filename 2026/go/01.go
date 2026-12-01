package main

import (
	"cmp"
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

func Problem01a() int {
	id_counts := read_id_counts()
	ids := slices.Collect(maps.Keys(id_counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(id_counts[b], id_counts[a])
	})

	return ids[0] * ids[1] * ids[2]
}

func Problem01b() int {
	id_counts := read_id_counts()
	ids := slices.Collect(maps.Keys(id_counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(id_counts[a], id_counts[b])
	})

	return ids[0] * ids[1] * ids[2]
}
