package main

import (
	"bufio"
	"fmt"
	"net/http"
)

func main() {

	resp, err := http.Get("https://gobyexample.com/http-client")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("resp status:", resp.StatusCode)

	scanner := bufio.NewScanner(resp.Body)
	for i := 0; scanner.Scan() && i < 15; i++ {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

}
