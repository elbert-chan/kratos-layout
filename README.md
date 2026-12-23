# Kratos Project Template

A Kratos v2 service template providing HTTP and gRPC transports, protobuf-first
APIs, Wire dependency injection, OpenAPI generation, and a small `Greeter`
example.

## Documentation

- Layering contract: [AGENTS.md](AGENTS.md)
- Application roles and composition: [docs/application-types.md](docs/application-types.md)
- Background worker lifecycle: [pkg/transport/worker](pkg/transport/worker/README.md)

## Layering Model

```text
client ──► (DTO) ──► [service] ──► (DO) ──► [biz/domain] ──► (DO) ──► [data] ──► (PO) ──► storage
                                                    ▲                    ▲
                                            declares│                    │ implements
                                                    └───── Repo IF ──────┘

client ──► (DTO) ──► [service] ──► (DO) ──► [biz/domain] ──► (DO) ──► [facade] ──► third party
                                                    ▲                    ▲
                                            declares│                    │ implements
                                                    └───── Relay IF ─────┘
```

See [AGENTS.md](AGENTS.md) for layer responsibilities, DTO / DO / PO definitions,
and dependency rules.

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
