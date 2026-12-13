# sfw-buildkite-go-demo

Small Go HTTP service (chi + uuid) used to show Buildkite CI downloading Go modules through the
[Socket Firewall](https://docs.socket.dev) running on AWS ECS Fargate in a private CI VPC.

## Endpoints

| Path | Response |
|---|---|
| `/health` | `{"status":"ok"}` |
| `/id` | a new UUID |
| `/stats?n=3,1,2` | `{"count":3,"sum":6,"mean":2,"sorted":[1,2,3]}` |

## How the build proves the firewall path

`.buildkite/ci.sh`:

- sets `GOPROXY` to `https://socket-firewall.ci.internal/go` (the firewall's route to `proxy.golang.org`)
- sets `GOTOOLCHAIN=local` and `GOFLAGS=-mod=readonly`, so nothing else is downloaded
- runs `go mod download -x` and fails if any module was fetched directly from `proxy.golang.org`,
  or if nothing went through the firewall
- runs `go vet` and `go test`

`go.sum` is committed, so module hashes are checked locally and the checksum database is not needed.
The demo CA for the internal ALB reaches the container through `SSL_CERT_FILE` and the read-only
`/etc/socket-firewall` mount. The pipeline targets `queue: default` and
`stack: socket-firewall-demo-buildkite`, so it only runs on agents inside the CI VPC.

## Run locally

```bash
go test ./...
go run .    # http://localhost:8080/stats?n=3,1,2
```
