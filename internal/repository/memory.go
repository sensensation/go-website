package repository

import (
	"errors"
	"sort"
	"time"

	"go-website/internal/models"
)

var ErrNotFound = errors.New("post not found")

type PostStore interface {
	AllPosts() []models.Post
	GetPost(id int) (models.Post, error)
}

type MemoryPostStore struct {
	posts []models.Post
}

func NewMemoryPostStore() *MemoryPostStore {
	now := time.Now()
	return &MemoryPostStore{
		posts: []models.Post{
			{
				ID:          1,
				Title:       "Getting Started with Go",
				Summary:     "What makes Go great for web backends and tooling.",
				Content:     "Go is a statically typed language built for developer productivity...",
				PublishedAt: now.AddDate(0, 0, -7),
				Author:      "Alex Smith",
				Tags:        []string{"go", "backend", "productivity"},
			},
			{
				ID:          2,
				Title:       "Why Clean Architecture Matters",
				Summary:     "Keep your codebase healthy as your product grows.",
				Content:     "Separation of concerns lets teams move faster without stepping on each other...",
				PublishedAt: now.AddDate(0, 0, -3),
				Author:      "Maria Garcia",
				Tags:        []string{"architecture", "best-practices"},
			},
			{
				ID:          3,
				Title:       "Shipping Your First Blog in Go",
				Summary:     "A tiny walkthrough showing routing, templates, and data.",
				Content:     "To build a blog we need to serve HTML templates, handle routes, and store posts...",
				PublishedAt: now,
				Author:      "Alex Smith",
				Tags:        []string{"go", "web", "tutorial"},
			},
		},
	}
}

func (m *MemoryPostStore) AllPosts() []models.Post {
	posts := make([]models.Post, len(m.posts))
	copy(posts, m.posts)

	sort.Slice(posts, func(i, j int) bool {
		return posts[i].PublishedAt.After(posts[j].PublishedAt)
	})

	return posts
}

func (m *MemoryPostStore) GetPost(id int) (models.Post, error) {
	for _, post := range m.posts {
		if post.ID == id {
			return post, nil
		}
	}
	return models.Post{}, ErrNotFound
}
