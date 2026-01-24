package main

import (
	"fmt"
	"net/http"
	"time"
)

func hello(w http.ResponseWriter, req *http.Request) {

	ctx := req.Context()
	fmt.Println("Server started")
	defer fmt.Println("hello handler ended")

	select {
	case <-time.After(4 * time.Second):
		fmt.Fprintf(w, "hey Dan")
	case <-ctx.Done():

		err := ctx.Err()
		fmt.Println("server:", err)
	}

}

func main() {

	http.HandleFunc("/hello", hello)

	http.ListenAndServe(":8090", nil)

}
