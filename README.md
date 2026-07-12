# gohaiku

A simple Go client for the Chat Haiku API.

## Installation

```bash
go get github.com/rootcomputerdev/gohaiku
```

## Quick Start

### Generate a single response

```go
package main

import (
    "context"
    "fmt"

    "github.com/rootcomputerdev/gohaiku"
)

func main() {
    client := gohaiku.New()

    text, err := client.Generate(
        context.Background(),
        gohaiku.Epos,
        "Explain goroutines in one paragraph.",
    )
    if err != nil {
        panic(err)
    }

    fmt.Println(text)
}
```

### Multi-turn chat

```go
resp, err := client.Chat(
    context.Background(),
    gohaiku.Koda,
    []gohaiku.Message{
        gohaiku.User("Write a fizzbuzz in Go."),
        gohaiku.Assistant("..."),
        gohaiku.User("Now add comments."),
    },
    gohaiku.Precise(),
)
if err != nil {
    panic(err)
}

fmt.Println(resp.Text)
```

### Custom generation parameters

```go
opts := gohaiku.Options{
    Temperature:   0.7,
    TopP:          0.9,
    MaxNewTokens:  1000,
    NoRepeatNGram: 4,
}

resp, err := client.Chat(
    context.Background(),
    gohaiku.Epos,
    []gohaiku.Message{
        gohaiku.User("Write a short story about a robot."),
    },
    opts,
)
```

### Sampler presets

```go
gohaiku.Precise()
gohaiku.Balanced()
gohaiku.Creative()
```

### Health check

```go
health, err := client.Health(
    context.Background(),
    gohaiku.Koda,
)
if err != nil {
    panic(err)
}

fmt.Printf("%+v\n", health.Raw)
```

## Error handling

```go
text, err := client.Generate(
    context.Background(),
    gohaiku.Epos,
    "Hello!",
)
if err != nil {
    if errors.Is(err, gohaiku.ErrEmptyReply) {
        // retry the request
    }

    var httpErr *gohaiku.HTTPError
    if errors.As(err, &httpErr) {
        fmt.Println(httpErr.Status)
    }

    panic(err)
}

fmt.Println(text)
```

## Features

* Simple API
* Full conversation history support
* Health endpoint support
* Automatic `<think>...</think>` stripping
* Typed errors
* No dependencies outside the Go standard library
