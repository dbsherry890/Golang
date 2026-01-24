package main

import "fmt"

type person struct {
	age  int
	name string
}

func newPerson(name string) *person {
	p := person{
		name: name,
		age:  30,
	}
	return &p
}

func main() {
	var wifey *person
	wifey = newPerson("Norsh")
	fmt.Println(*wifey)
}
