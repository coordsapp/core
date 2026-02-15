# core
MIT-licensed reference implementation of Coords protocol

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
