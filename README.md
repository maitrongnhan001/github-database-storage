# github-data-storage

Reusable Go package for storing and querying JSON documents in a GitHub repository (one branch per day).

## Features

- Store JSON payloads or dynamic entities by index into date branches.
- Query all entries for a given index and date.
- Optional typed unmarshaling via `model.UnmarshalEntities`.

## Requirements

- `git` on `PATH` (the client clones, commits, and pushes via shell commands).

## Public API

- `NewClient(cfg Config, logger Logger) (*Client, error)`
- `(*Client).StoreData(index string, payload []byte) error`
- `(*Client).StoreEntity(index string, e model.Entity) error`
- `(*Client).QueryData(index, date string) ([]model.Entity, error)`

## Configuration

```go
cfg := githubstore.Config{
    RemoteURL:      os.Getenv("GIT_DATABASE_REMOTE_PATH"),
    GitUsername:    os.Getenv("GIT_USERNAME"),
    GitToken:       os.Getenv("GIT_TOKEN"),
    DefaultBranch:  "master",
    BranchPrefix:   "gold-price-",
    WorkDir:        "", // optional; defaults to os.TempDir()
    CommandTimeout: 30 * time.Second,
}
```

`RemoteURL` is required. For HTTPS auth, set both `GitUsername` and `GitToken`.

Branches are named `{BranchPrefix}{DD-MM-YYYY}` (for example `gold-price-16-05-2026`).

## Example

```go
package main

import (
    "log"
    "os"
    "time"

    githubstore "trade-github-store"
    "trade-github-store/model"
)

func main() {
    client, err := githubstore.NewClient(githubstore.Config{
        RemoteURL:     os.Getenv("GIT_DATABASE_REMOTE_PATH"),
        GitUsername:   os.Getenv("GIT_USERNAME"),
        GitToken:      os.Getenv("GIT_TOKEN"),
        DefaultBranch: "main",
        BranchPrefix:  "gold-price-",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }

    // Store a dynamic document
    doc := model.NewEntity()
    doc.Set("source", "sjc")
    doc.Set("buy", 100.0)
    doc.Set("sell", 102.0)
    doc.Set("currency", "VND")
    doc.Set("time", time.Now().UTC().Format(time.RFC3339))
    if err := client.StoreEntity("sjc-ring", doc); err != nil {
        log.Fatal(err)
    }

    // Query today's branch (date format must match branch naming: DD-MM-YYYY)
    date := time.Now().Format("02-01-2006")
    rows, err := client.QueryData("sjc-ring", date)
    if err != nil {
        log.Fatal(err)
    }

    for _, row := range rows {
        source, _ := row.Get("source")
        log.Printf("source=%v", source)
    }

    // Optional: map rows to a struct
    prices, err := model.UnmarshalEntities[model.GoldPrice](rows)
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("loaded %d gold price row(s)", len(prices))
}
```

### Local development

```bash
go mod edit -replace trade-github-store=/absolute/path/to/github-data-storage
```
