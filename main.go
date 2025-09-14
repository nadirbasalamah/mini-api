package main

import (
	"log"
	"mini-api/controllers"
	"net/http"
)

func main() {
	http.HandleFunc("GET /posts", controllers.GetPosts)

	http.HandleFunc("POST /posts", controllers.CreatePost)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
