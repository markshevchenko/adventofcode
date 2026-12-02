package main

import (
	"cmp"
	"os"
	"slices"
)

func read_program() []byte {
	bytes, err := os.ReadFile("../02.prod.txt")
	if err != nil {
		panic(err)
	}

	return bytes[:len(bytes)-1] // trim finish '\n'
}

func problem02a() int {
	program := read_program()
	shifts := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	position := 0
	result := 0
	for _, c := range program {
		shift := shifts[c]
		var distance int
		if shift > position {
			distance = shift - position
		} else {
			distance = 6 - (position - shift)
		}
		result += distance
		position = shift
	}

	return result
}

func problem02b() int {
	program := read_program()
	shifts := map[byte]int{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	slices.SortFunc(program, func(a, b byte) int {
		return cmp.Compare(shifts[b], shifts[a])
	})

	shifts['r'] = 0
	position := 0
	result := 0
	for _, c := range program {
		shift := shifts[c]
		var distance int
		if shift > position {
			distance = shift - position
		} else {
			distance = 6 - (position - shift)
		}
		result += distance
		position = shift
	}

	return result
}
