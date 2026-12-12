package main

import (
	"cmp"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

type counter struct {
	id    string
	count int
}

func main() {
	c, err := os.ReadFile("./input.txt")
	if err != nil {
		fmt.Println("failed to read input file")
		os.Exit(1)
	}

	var ids []string
	switch runtime.GOOS {
	case "windows":
		ids = strings.Split(string(c), "\r\n")
	default:
		ids = strings.Split(string(c), "\n")
	}

	m := make(map[string]int)
	var unique []string
	for _, v := range ids {
		if _, ok := m[v]; !ok {
			m[v] = 0
			unique = append(unique, v)
		}

		m[v] = m[v] + 1
	}

	var counters []counter
	for k, v := range m {
		counters = append(counters, counter{
			id:    k,
			count: v,
		})
	}

	slices.SortFunc(counters, func(a, b counter) int {
		return cmp.Compare(a.count, b.count)
	})

	result := 1
	for i := range 3 {
		id, err := strconv.Atoi(counters[i].id)
		if err != nil {
			fmt.Printf("failed to convert id: %s to int \n", counters[i].id)
		}

		result = result * id
	}

	fmt.Println("puzzle answer: ", result)
}
