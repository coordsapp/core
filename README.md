# core
MIT-licensed reference implementation of Coords protocol

## Library

The codec lives in the public `coords` package (`github.com/coordsapp/core/coords`), not under `internal/` — any Go module can import it directly rather than reimplementing encode/decode logic. `cloud` does this already (see `cloud/internal/resolver/l1.go`); external consumers of the protocol (e.g. Landos, Landblock) can do the same instead of hand-rolling their own checksum/formatting logic.

```go
import "github.com/coordsapp/core/coords"

uri, err := coords.Encode(37.7749, -122.4194, 15.25)
lat, lng, alt, err := coords.Decode(uri)
```

## CLI

Build:

```bash
go build ./cmd/coords
```

Encode:

```bash
coords encode 37.7749 -122.4194 15.25
```

Decode:

```bash
coords decode "coords:l1:v1:37.774900,-122.419400,15.25*1c86401e"
```
