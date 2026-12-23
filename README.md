# Gator

Gator is a command-line RSS feed aggregator written in Go as part of the Boot.dev backend developer path. It collects posts from RSS feeds, stores them in PostgreSQL, and lets users browse recent posts from the feeds they follow.

## Features

- Register and switch between local users.
- Add, follow, and unfollow RSS feeds.
- Automatically fetch new posts at a configurable interval.
- Store posts in PostgreSQL and skip duplicate URLs.
- Browse recent posts from followed feeds.

## Requirements

- Go 1.27.4 or newer
- PostgreSQL
- Git and Goose (for database setup)
- An internet connection to fetch RSS feeds

## Installation

Install Gator using Go:

```bash
go install github.com/sebastianklemkosky/gator@latest
```

Make sure your Go binary directory is on your PATH. On Linux or macOS, if you have not set a custom GOBIN, you can use:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Once installed, run the CLI using the `gator` command.

## Database Setup

Make sure PostgreSQL is running. Create a database named `gator` using an existing PostgreSQL account with permission to create databases:

```bash
psql -h localhost -U postgres -c "CREATE DATABASE gator;"
```

Clone the repository to access the database migrations:

```bash
git clone https://github.com/sebastianklemkosky/gator.git
cd gator
```

Install Goose and apply the migrations:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest

goose -dir sql/schema postgres "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable" up
```

Replace `YOUR_PASSWORD` with your PostgreSQL password (URL-encoded if necessary). Adjust the username, host, or port if your PostgreSQL setup differs. The example assumes a local development database.

## Configuration

Create a file named `.gatorconfig.json` in your home directory:

```json
{
  "db_url": "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Use the same database connection details as above. Gator updates the current user automatically when you register or log in. Keep this file private because it contains your database credentials. On Linux or macOS, you can restrict access with `chmod 600 ~/.gatorconfig.json`.

## Getting Started

Register a user and add an RSS feed:

```bash
gator register alice
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml
```

Adding a feed automatically follows it for the current user.

Start collecting posts:

```bash
gator agg 1m
```

The aggregator fetches one feed per interval and keeps running until stopped with Ctrl+C.

Open another terminal to browse posts:

```bash
gator browse
gator browse 5
```

By default, `browse` displays two posts. Provide a limit to display more posts.

## Commands

| Command | Description |
| --- | --- |
| `gator register <username>` | Register a new user and select them. |
| `gator login <username>` | Switch to an existing local user. |
| `gator users` | List registered users. |
| `gator addfeed <name> <url>` | Add a new RSS feed and follow it. |
| `gator feeds` | List all available feeds. |
| `gator follow <url>` | Follow an existing feed. |
| `gator following` | List feeds followed by the current user. |
| `gator unfollow <url>` | Unfollow a feed. |
| `gator agg <duration>` | Collect posts at the specified interval (e.g., 30s or 1m). |
| `gator browse [limit]` | Display recent posts from followed feeds. |
| `gator reset` | Delete all users and their associated data. **Warning: destructive.** |

## Development

Run Gator from source during development:

```bash
go run . browse
```

Build a standalone executable:

```bash
go build -o gator .
./gator browse
```

The compiled executable does not require the Go toolchain at runtime, but it still requires access to the configured PostgreSQL database.

Database migrations are located in `sql/schema/`. SQL queries are located in `sql/queries/`, and the Go database code is generated using sqlc.

## Technologies

- Go
- PostgreSQL
- sqlc
- Goose
- RSS/XML
