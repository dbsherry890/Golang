package main

import (
	"fmt"
	"os/exec"
	"time"
)

func main() {
	fmt.Println("Starting")

	currentFolder := exec.Command("pwd")
	curFoldOutput, err := currentFolder.Output()
	if err != nil {
		panic(err)
	}

	time.Sleep(time.Second * 2)
	fmt.Println(string(curFoldOutput))
}
