package models

type Post struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type PostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}
