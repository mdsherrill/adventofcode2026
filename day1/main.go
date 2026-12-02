package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type kv struct {
	Key   string
	Value int
}

func main() {
	resp, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	id := strings.Split(string(resp), "\r\n")
	IDMap := make(map[string]int)
	var keys []string

	for _, id := range id {
		if _, ok := IDMap[id]; ok {
			IDMap[id]++
		} else {
			IDMap[id] = 1
			keys = append(keys, id)
		}
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return IDMap[keys[i]] > IDMap[keys[j]]
	})

	result := 1
	for _, v := range keys[:3] {
		fmt.Printf("ID: %v, Occurences: %v\n", v, IDMap[v])
		if num, err := strconv.Atoi(v); err == nil {
			result = result * num
		}
	}

	fmt.Printf("the top 3 IDs are: %v, the final values multiplied is %v", keys[:3], result)
}
