package models

import "time"

type Post struct {
	ID          int
	Title       string
	Summary     string
	Content     string
	PublishedAt time.Time
	Author      string
	Tags        []string
}
