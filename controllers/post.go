package controllers

import (
	"encoding/json"
	"io"
	"mini-api/models"
	"net/http"
)

var db []models.Post = []models.Post{}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	response := models.Response[[]models.Post]{
		Message: "all posts",
		Data:    db,
	}

	res, err := json.Marshal(&response)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("parse JSON failed"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	req, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("parse body failed"))
		return
	}

	r.Body.Close()

	if !json.Valid(req) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte("parse JSON failed"))
		return
	}

	var newPost models.PostRequest
	if err := json.Unmarshal(req, &newPost); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte("parse body failed"))
		return
	}

	post := models.Post{
		ID:      uint(len(db) + 1),
		Title:   newPost.Title,
		Content: newPost.Content,
	}

	db = append(db, post)

	response := models.Response[models.Post]{
		Message: "post created",
		Data:    post,
	}

	res, err := json.Marshal(&response)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("parse JSON failed"))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(res)
}
