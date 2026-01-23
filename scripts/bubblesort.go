package main

import (
	"fmt"
	"os"
	"strings"
	"bufio"
	"strconv"
)

func swap(a []int, i int){
	var temp int
	temp = a[i]
	a[i] = a[i+1]
	a[i+1] = temp
}

func BubbleSort(s []int){
	n := len(s)

	for pass := 0; pass < n-1; pass++ {
		for i := 0; i < n-pass-1; i++{
			if s[i] > s[i+1] {
				swap(s, i)
			}
		}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter some ints dawg")

  line, err := reader.ReadString('\n')
	if err != nil { panic(err) }
	fields := strings.Fields(line)
	fmt.Printf("This what you gave me: %q\n", fields)

	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f) 
		if err != nil { continue }

		nums = append(nums, n)
	}
	fmt.Println(nums)
	
	
	BubbleSort(nums)
	fmt.Println(nums)
	
}
