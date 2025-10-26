package main

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"go-website/internal/handlers"
	"go-website/internal/repository"
)

func main() {
	templates, err := loadTemplates()
	if err != nil {
		log.Fatalf("failed to load templates: %v", err)
	}

	postStore := repository.NewMemoryPostStore()
	blogHandlers := handlers.NewBlog(templates, postStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/", blogHandlers.Home)
	mux.HandleFunc("/posts/", blogHandlers.PostDetail)

	server := &http.Server{
		Addr:         ":8081",
		Handler:      requestLogger(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("starting blog server on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

func loadTemplates() (*template.Template, error) {
	return template.New("layout.html").ParseFiles(
		"templates/layout.html",
		"templates/home.html",
		"templates/post.html",
	)
}

func requestLogger(next http.Handler) http.Handler {
	logger := log.New(os.Stdout, "[http] ", log.LstdFlags)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
