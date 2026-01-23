package main

import (
	"fmt"
	"strings"
)

func main(){
	fmt.Println("Enter a name big boi")
	var x string
	fmt.Scan(&x)
	if strings.HasPrefix(x, "i") &&  strings.HasSuffix(x, "n") && strings.Contains(x[1:len(x)], "a") {
		fmt.Println("Found!")
	} else {
		fmt.Println("Not Found")
	}
}
