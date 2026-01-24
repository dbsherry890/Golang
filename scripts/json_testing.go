package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
)

type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func jsonTest() {
	ch := make(chan string)

	go func() {
		userID := flag.Int("id", 1, "ID of the post to fetch")
		flag.Parse()

		url := fmt.Sprintf("https://jsonplaceholder.typicode.com/users/%d", *userID)

		resp, err := http.Get(url)
		if err != nil {
			ch <- fmt.Sprint(err)
			return
		}

		flag.Parse()
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)

		var user User
		if err := json.Unmarshal(data, &user); err != nil {
			ch <- fmt.Sprint(err)
			return
		}

		ch <- fmt.Sprintf("User %d's name is %s and their email is %s", user.ID, user.Name, user.Email)
	}()

	fmt.Println(<-ch)
	//
	// go func() {
	// 	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	// 	if err != nil {
	// 		ch <- fmt.Sprintf("Error: %v", err)
	// 		return
	// 	}
	// 	defer resp.Body.Close()
	//
	// 	data, _ := io.ReadAll(resp.Body)
	//
	// 	var post Post
	// 	if err := json.Unmarshal(data, &post); err != nil {
	// 		ch <- fmt.Sprintf("Unmarshal error: %v", err)
	// 		return
	// 	}
	//
	// 	ch <- fmt.Sprintf("Post #%d: %s", post.ID, post.Title)
	// }()

	// fmt.Println(<-ch)
}
