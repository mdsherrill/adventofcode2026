package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	reverse := flag.Bool("reverse", false, "toggle reverse order")
	flag.Parse()

	resp, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	id := strings.Split(string(resp), "\r\n")
	IDMap := make(map[string]int)
	var keys []string

	for _, id := range id {
		if id != "" {
			if _, ok := IDMap[id]; ok {
				IDMap[id]++
			} else {
				IDMap[id] = 1
				keys = append(keys, id)
			}
		}
	}

	printOrder := "TOP"
	if *reverse {
		printOrder = "BOTTOM"
		sort.SliceStable(keys, func(i, j int) bool {
			return IDMap[keys[i]] < IDMap[keys[j]]
		})
	} else {
		sort.SliceStable(keys, func(i, j int) bool {
			return IDMap[keys[i]] > IDMap[keys[j]]
		})
	}

	result := 1
	for _, v := range keys[:3] {
		fmt.Printf("ID: %v, Occurences: %v\n", v, IDMap[v])
		if num, err := strconv.Atoi(v); err == nil {
			result = result * num
		}
	}

	fmt.Printf("The %v 3 IDs are: %v. The product of the three is %v.", printOrder, keys[:3], result)
}
