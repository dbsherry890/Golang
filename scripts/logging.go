package main

import (
	// "bytes"
	// "fmt"
	"log"
	"os"
)

func main() {
	log.Println("standard logging")

	log.SetFlags(log.Lmicroseconds)
	log.SetPrefix("Yuh logging:")
	log.Println("non-standard logging")

	yuhlog := log.New(os.Stdout, "yuh:", log.Lshortfile)
	yuhlog.Println("YOu the man Dan")

}
