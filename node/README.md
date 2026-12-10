# PLUITS Peer Node (first protocol)

This is an independent Go module using only the Go standard library. It is an initial self-owned, peer-to-peer data replication prototype—not a finished blockchain or production database.

## Run a node

```sh
cd node
PLUITS_NODE_KEY='replace-with-a-long-random-secret' go run . -listen :8787
```

Each node stores its own append-only journal at `./data/node.journal`. The journal is hash-chained (SHA-256), validated on startup, and fsynced after each accepted record. No hosted database is used.

## Add a record

```sh
curl -X POST http://localhost:8787/v1/records \
  -H 'Content-Type: application/json' \
  -H 'X-PLUITS-Node-Key: replace-with-a-long-random-secret' \
  -d '{"type":"note","data":{"message":"PLUITS local node"}}'
```

## Connect peers

Set `PLUITS_NODE_PEERS` to comma-separated peer base URLs on every node. Nodes attempt to replicate their journal to peers every 15 seconds. Peers must use the same shared node key and be reachable over the network.

Endpoints: `GET /v1/health`, `GET /v1/records` (authenticated), `POST /v1/records` (authenticated), `POST /v1/replicate` (authenticated).

## Important limitations

- This prototype is not a consensus blockchain: it has no proof-of-work, Byzantine fault tolerance, fork choice, peer discovery, encrypted transport, or key-based identities.
- Replication is one-way per configured peer list and requires reachable nodes. Use HTTPS/reverse proxy or a private network before exposing it publicly.
- Never expose the node to the public internet with a weak shared secret.
- A node runs only while its host device is powered and connected. Source code in GitHub does not run by itself.
- Run tests with `go test ./...`.
