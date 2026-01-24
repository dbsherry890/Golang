package main

import (
	"flag" // implements command-line flag parsing.
	"fmt"
	"os"
)

func main() {
	// Here is where you'll test completions
	s := flag.String("name", "default", "a string flag")
	fmt.Println(*s)

	// not sure what's happening here
	fooCmd := flag.NewFlagSet("foo", flag.ExitOnError)
	fooEnable := fooCmd.Bool("enable", false, "enable")
	fooName := fooCmd.String("name", "Dan", "name")

	if len(os.Args) < 2 {
		fmt.Println("Need that foo command playa")
		os.Exit(1)
	}

	fooCmd.Parse(os.Args[2:])
	fmt.Println("enable:", *fooEnable)
	fmt.Println("name:", *fooName)
}
