# Build note

The peer node is intentionally an independent Go module. From this directory run `go test ./...`, `go vet ./...`, then `go run .` with `PLUITS_NODE_KEY` set. No external Go modules are required by this node.
