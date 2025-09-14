# mini-api

Simple REST API app written in Go with standard libraries

## How to Use

1. Clone this repository

2. Run the application

```sh
go run main.go
```

3. Send the requests via `curl` or Postman (or other similiar applications)

## Available Endpoints

- `GET /posts`: returns all posts
- `POST /posts`: create a new post

Example with `curl` command:

```sh
# create a new post
curl -X POST "http://localhost:8080/posts" \
  -H "Content-Type: application/json" \
  -d '{"title":"post title","content":"post content"}'
```
