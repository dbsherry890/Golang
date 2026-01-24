package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Post represents a simple blog post structure
type Post struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Author string `json:"author"`
}

// In-memory database
var posts = map[string]Post{}

// }
//
// var posts = map[string]Post{
// 	"1": {"1", "Hello Chi", "This is a post about Chi router.", "Dan"},
// 	"2": {"2", "Routing in Go", "Learning how to use the chi router.", "Nicole"},
// 	"3": {"3", "Routing in Go", "Learning how to use the chi router.", "Dan"},
// 	"4": {"4", "Routing in Go", "Learning how to use the chi router.", "Nicole"},
// }

func loadPostsFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var postList []Post
	if err := json.NewDecoder(file).Decode(&postList); err != nil {
		return err
	}

	for _, post := range postList {
		posts[post.ID] = post
	}
	return nil
}

func main() {
	if err := loadPostsFromFile("posts.json"); err != nil {
		log.Fatalf("Failed to load posts: %v", err)
	}

	r := chi.NewRouter()
	// Add some default middleware
	r.Use(middleware.Logger)    // Logs every request
	r.Use(middleware.Recoverer) // Recovers from panics
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// Basic routes
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"message": "Welcome to Chi Router!"}`))
	})

	// Grouped routes
	r.Route("/posts", func(r chi.Router) {
		r.Get("/", getAllPosts)
		r.Post("/", createPost)
		r.Get("/{postID}", getPostByID)
		r.Delete("/{postID}", deletePostByID)
	})

	fmt.Println("✅ Server started at http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}

// Handlers

func getAllPosts(w http.ResponseWriter, r *http.Request) {

	author := r.URL.Query().Get("author")

	filtered := []Post{}

	for _, post := range posts {
		if author != "" && post.Author != author {
			continue
		}
		filtered = append(filtered, post)
	}

	json.NewEncoder(w).Encode(filtered)
}

func getPostByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "postID")
	post, ok := posts[id]
	if !ok {
		http.Error(w, `{"error":"Post not found"}`, http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(post)
}

func createPost(w http.ResponseWriter, r *http.Request) {
	var newPost Post
	if err := json.NewDecoder(r.Body).Decode(&newPost); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}
	posts[newPost.ID] = newPost
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newPost)
}

func deletePostByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "postID")
	if _, ok := posts[id]; !ok {
		http.Error(w, `{"error":"Post not found"}`, http.StatusNotFound)
		return
	}
	delete(posts, id)
	w.WriteHeader(http.StatusNoContent)
}
