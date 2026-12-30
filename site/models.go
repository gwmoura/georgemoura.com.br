package main

import (
	"html/template"
	"time"
)

// PostPage é o post já renderizado, com o código destacado, dentro do layout.
type PostPage struct {
	Post
	Content template.HTML
}

// ListPage é uma página que lista posts (início e blog).
type ListPage struct {
	Page
	Posts []Post
}

// Post - basic struct for content of site
type Post struct {
	Title       string
	Description string
	Link        string
	Keywords    string
	AuthorName  string
	AuthorEmail string
	CreatedAt   time.Time
	PostType    string
	FriendlyId  string
	// GeneratedByAI troca a assinatura do post e tira o autor dos dados estruturados
	GeneratedByAI bool
}
