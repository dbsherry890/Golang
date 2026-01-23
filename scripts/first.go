package main

import (
	"fmt"
	"slices"
	"strconv"
)

func main() {
	fmt.Println("Gimme 3 ints big boi")
	x := make([]int, 0, 3)
	for {
		var token string

		fmt.Scan(&token)
		if token == "X" || token == "x" {
			break
		}

		n, err := strconv.Atoi(token)
		if err != nil {
			fmt.Println("can't convert")
			continue
		}

		x = append(x, n)
		slices.Sort(x)
		fmt.Println(x)
	}
}
