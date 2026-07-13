# Gator

Gator is a command-line RSS feed aggregator written in Go. It lets you register
users, follow RSS feeds, continuously scrape those feeds into a Postgres
database, and browse the posts you've collected.

## Prerequisites

To run Gator you'll need two things installed on your machine:

- **[Go](https://go.dev/doc/install)** (1.23 or newer) — to install and build the CLI.
- **[PostgreSQL](https://www.postgresql.org/download/)** (v15+ recommended) — Gator stores all users, feeds, and posts in a Postgres database.

## Installation

Install the `gator` CLI with `go install`:

```bash
go install github.com/Wuningson/gator@latest
```

This builds the binary and places it on your `$PATH` (in `$(go env GOPATH)/bin`),
so make sure that directory is on your `PATH`.

## Configuration

Gator reads its settings from a JSON config file named `.gatorconfig.json` in
your home directory (`~/.gatorconfig.json`).

Create the file with your Postgres connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` — the connection string for your local Postgres database.
- `current_user_name` — leave this empty; Gator sets it for you when you log in or register.

You'll also need to create the `gator` database in Postgres and run the SQL
migrations in `sql/schema` against it (for example with
[goose](https://github.com/pressly/goose)) before using the app.

## Usage

Run commands with `gator <command> [args...]`. A few of the things you can do:

```bash
# Create a new user and log in as them
gator register <name>

# Switch to an existing user
gator login <name>

# List all registered users (the current one is marked)
gator users

# Add a feed (and automatically follow it)
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml

# List every feed in the database
gator feeds

# Follow / unfollow an existing feed by URL
gator follow https://blog.boot.dev/index.xml
gator unfollow https://blog.boot.dev/index.xml

# See which feeds the current user follows
gator following

# Continuously scrape followed feeds, fetching once per duration (e.g. 1m, 30s)
gator agg 1m

# Browse the latest posts from feeds you follow (optional limit, default 2)
gator browse 10
```

Start the aggregator with `gator agg <duration>` in one terminal to keep pulling
new posts, then use `gator browse` in another to read them.
