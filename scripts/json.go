package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	Makejson()
}

type Person struct {
	First_name string
	Last_name  string
	Height     int
}

func Makejson() {
	p1 := Person{
		First_name: "Dan",
		Last_name:  "Sherry",
		Height:     72,
	}

	barr, err := json.Marshal(p1) // returns a slice of bytes
	if err != nil {
		fmt.Println("Failed")
	}

	// fmt.Println(string(barr))
	fmt.Println(tostruct(barr))

}

func tostruct(barr []byte) (x Person) {
	err := json.Unmarshal(barr, &x)
	if err != nil {
		panic(err)
	}
	return x
}
