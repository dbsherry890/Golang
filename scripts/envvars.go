package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	// print one env var
	os.Setenv("NAME", "Daniel S")
	fmt.Println("Name var:", os.Getenv("NAME"))

	// print all env vars
	for _, val := range os.Environ() {
		pair := strings.SplitN(val, "=", 1)
		fmt.Println(pair)
	}

}
