# go_infr_message

Go utilities for applications that exchange JSON events. A consumer can check the event type and decode the body into a Go type without choosing a timestamp format. The module also includes Redis cache helpers, logging and health monitoring.

## Install

Use Go 1.22.4 or newer. The envelope package imports only the standard library.

```sh
go get github.com/roboricindustries/go_infr_message/envelope@v0.2.20
```

## Decode an event

```go
package main

import (
    "fmt"
    "log"

    "github.com/roboricindustries/go_infr_message/envelope"
)

type Item struct {
    Name  string
    Count int
}

func main() {
    data := []byte(`{"head":{"event_type":"stock.added"},"body":{"name":"pen","count":3}}`)
    item, err := envelope.DecodeBody[Item](data, "stock.added")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(item.Name, item.Count) // pen 3
}
```

## Choosing a reader

| Package | Use it when |
| --- | --- |
| `envelope` | You know the expected event and need only its typed body. |
| `messages` | You need the full header with an RFC 3339 timestamp (`time.Time`). |
| `src/v1/messages` | You need the full header with an integer timestamp. |

Both full-message packages expose `GetEventType` for routing and `Convert` for JSON decoding. Their body types differ as well. Select the package that matches the producer when decoding a full message.

### Handling errors

Use `errors.Is` with the following errors from `envelope`.

| Error | Meaning |
| --- | --- |
| `ErrMissingEvent` | The expected event or the received event is empty or whitespace only. |
| `ErrUnexpectedEvent` | The event value differs from the expected string. Matching is case sensitive. |
| `ErrMissingBody` | The body is missing or null. Values such as zero and false are valid. |

Malformed JSON and type errors wrap the original error for `errors.As`. On any failure the result is the zero value of the requested type. The decoder ignores header fields other than `event_type` and follows `encoding/json` rules for the body. Validate required fields and business constraints in your handler. Limit input size before decoding untrusted messages.

## Development

```sh
go test -mod=readonly ./...
go vet ./...
```

Tests use synthetic events and run without a Redis server. To add a format, include a round-trip test and an example covering an invalid input.

## License

[MIT](LICENSE)
