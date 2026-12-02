# Hacker News Clone

A Hacker News-inspired web application written in Go. This is a learning project for practicing Go concepts such as HTTP handlers, middleware, HTML templates, sessions, authentication, and SQLite repositories without using a web framework taught by [Joseph Abah](https://github.com/joefazee).

## Features

- User registration and login
- Password hashing with bcrypt
- Session-based authentication
- Submit, list, search, and sort posts
- Vote for posts
- Add comments to posts
- Pagination
- Server-side HTML rendering
- Static CSS serving

## Requirements

- Go 1.24 or newer
- A C compiler supported by `cgo`
- SQLite

The SQLite database driver is `github.com/mattn/go-sqlite3`, so CGO must be enabled.

## Getting Started

Clone the repository and start the application:

```bash
git clone https://github.com/Dapo-Obembe/hnews-golang.git
cd hnews-golang
go mod tidy
go run .
```

Open [http://localhost:8089](http://localhost:8089) in your browser.

The application uses `users_database.db` in the project root. Database initialization SQL is also available in `script/table.sql`.

## Usage

1. Register a new account.
2. Log in with your email and password.
3. Open **Submit** to add a post.
4. Vote or comment on posts from the home page.

The main routes are:

| Route       | Description                                    |
| ----------- | ---------------------------------------------- |
| `/`         | View posts                                     |
| `/register` | Create an account                              |
| `/login`    | Log in                                         |
| `/logout`   | Log out                                        |
| `/submit`   | Submit a post (authentication required)        |
| `/vote`     | Vote for a post (authentication required)      |
| `/comments` | View or add comments (authentication required) |
| `/about`    | About page                                     |
| `/contact`  | Contact page                                   |
| `/public/*` | Static assets                                  |

You can filter posts with query parameters, for example:

```text
/?q=golang&order_by=popular&page=1&page_size=10
```

- `q`: Search posts by title
- `order_by`: Use `popular` to sort by vote count
- `page`: Page number
- `page_size`: Number of posts per page

## Running Tests

The test suite uses an isolated in-memory SQLite database:

```bash
go test ./...
```

## Project Structure

```text
.
├── main.go              # Application startup and database connection
├── server.go            # HTTP server configuration
├── routes.go            # Route and middleware setup
├── handlers.go          # HTTP request handlers
├── middlewares.go       # Authentication and logging middleware
├── models.go            # Application domain models
├── post_repository.go   # Post, comment, and vote database operations
├── user_repository.go   # User and profile database operations
├── render.go            # Template rendering helpers
├── templates/           # HTML templates
├── public/css/          # Static stylesheets
└── script/table.sql     # SQLite table definitions
```

## Technology

- Go
- Standard library `net/http`
- SQLite
- `github.com/mattn/go-sqlite3`
- `golang.org/x/crypto/bcrypt`
- `github.com/golangcollege/sessions`
- `github.com/justinas/alice`
- HTML and CSS

## Learning Notes

This project is intentionally built without a web framework. The goal is to understand the underlying pieces of a web application before introducing an opinionated framework such as Gin or Fiber.
