# Kratos Project Template

A Kratos v2 service template providing HTTP and gRPC transports, protobuf-first
APIs, Wire dependency injection, OpenAPI generation, and a small `Greeter`
example.

## Documentation

- Layering contract: [AGENTS.md](AGENTS.md)
- Application roles and composition: [docs/application-types.md](docs/application-types.md)
- Background worker lifecycle: [pkg/transport/worker](pkg/transport/worker/README.md)

## Architecture

![Architecture](docs/architecture.png)

Solid arrows are calls; dashed arrows are interface implementations. Before the
domain split the DO / Repo / Relay interfaces live in `biz`; after the split they
move to `domain`, and `data` / `facade` implement them. See [AGENTS.md](AGENTS.md)
for the layering contract.

## Quick Start

```bash
kratos new myapp --repo-url="https://github.com/elbert-chan/kratos-layout.git"
cd myapp
make init
make all
make build
go test ./...
./bin/server -conf ./configs
```

## Docker

```bash
docker build -t <your-image-name> .
docker run --rm -p 8000:8000 -p 9000:9000 \
  -v </path/to/your/configs>:/data/conf \
  <your-image-name>
```
