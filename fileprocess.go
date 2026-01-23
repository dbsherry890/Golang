package main

import (
	"fmt"
	"os"
	"strings"
)

// defining a Name struct
type Name struct {
	fname string
	lname string
}

// helper func to only get 20 characters of a string
func limit20(s string) string {
	if len(s) > 20 {
		return s[:20]
	}
	return s
}

func main() {
	var file string
	fmt.Println("Name of file: ")

	// process filename
	if _, err := fmt.Scan(&file); err != nil {
		fmt.Println("error reading file name brodie: ", err)
		return
	}

	// reading every line into memory
	data, err := os.ReadFile(file)
	if err != nil { fmt.Println("error reading", err) 
		return
	}

	// splitting lines into individual lines
	lines := strings.Split(string(data), "\n")


	// initialize slice of structs with len=0
	names := make([]Name, 0)

	// iterate through each line 
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" { continue }
	

		// for each line get the 2 tokens
		fields := strings.Fields(line)
		if len(fields) != 2 { continue }

		// make the struct with the tokens
		n := Name{
			fname: limit20(fields[0]),
			lname: limit20(fields[1]),
		}

		names = append(names, n)
	}

	for _, n := range names {
		fmt.Println(n.fname, n.lname)
	}

}
