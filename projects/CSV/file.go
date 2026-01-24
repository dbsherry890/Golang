package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("golang/projects/CSV/myfile.csv")
	if err != nil {
		log.Fatalf("Error opening file: %s", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// print records one by one
	fmt.Println("\nRecords:")
	for {
		record, err := reader.Read()
		if err != nil {
			// EOF is expected at the end
			if err.Error() == "EOF" {
				break
			}
			fmt.Println("Error reading record:", err)
			break
		}
		fmt.Println(strings.Join(record, ", "))
	}
}
