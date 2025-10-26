## go-website

Tiny blog stub built with the Go standard library.

### Requirements
- Go 1.22+

### Run
```bash
go run .
```
- Home: http://localhost:8080/
- Posts: http://localhost:8080/posts/1 (and 2, 3)
- Stop with `Ctrl+C`

### Layout
```
.
├── main.go
├── internal
│   ├── handlers/blog.go
│   ├── models/post.go
│   └── repository/memory.go
└── templates
    ├── layout.html
    ├── home.html
    └── post.html
```

### Next
1. Replace the in-memory store with a database.
2. Add create/edit/delete handlers.
3. Tweak the templates or add front-end assets.
