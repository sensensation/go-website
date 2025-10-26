package handlers

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-website/internal/models"
	"go-website/internal/repository"
)

type Blog struct {
	templates *template.Template
	posts     repository.PostStore
}

func NewBlog(templates *template.Template, posts repository.PostStore) *Blog {
	return &Blog{
		templates: templates,
		posts:     posts,
	}
}

func (b *Blog) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := struct {
		Posts []models.Post
	}{
		Posts: b.posts.AllPosts(),
	}

	b.render(w, "home", "Go Blog", data)
}

func (b *Blog) PostDetail(w http.ResponseWriter, r *http.Request) {
	id, err := postIDFromPath(r.URL.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	post, err := b.posts.GetPost(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load post", http.StatusInternalServerError)
		return
	}

	data := struct {
		Post models.Post
	}{
		Post: post,
	}

	b.render(w, "post", post.Title, data)
}

func (b *Blog) render(w http.ResponseWriter, tmpl, title string, content any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := b.templates.ExecuteTemplate(w, "layout.html", struct {
		Title           string
		Now             time.Time
		ContentTemplate string
		Content         any
	}{
		Title:           title,
		Now:             time.Now(),
		ContentTemplate: tmpl,
		Content:         content,
	}); err != nil {
		http.Error(w, "template rendering error", http.StatusInternalServerError)
	}
}

func postIDFromPath(path string) (int, error) {
	trimmed := strings.TrimPrefix(path, "/posts/")
	if trimmed == "" || strings.Contains(trimmed, "/") {
		return 0, errors.New("invalid path")
	}
	return strconv.Atoi(trimmed)
}
