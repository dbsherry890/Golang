package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() { // infinte loop
		ucl := strings.ToUpper(scanner.Text()) //'upper cased line'
		fmt.Println(ucl)
	}

	// print if no error
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
