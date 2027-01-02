# gRPC client and server template in Go

A small Go template for gRPC: a proto3 service definition, the generated code, a server and a command line client. The example domain is a toy proof of stake blockchain, held in memory. It has no cryptography, consensus or networking between nodes.

## What the server does

The `Blockchain` service in [proto/main.proto](proto/main.proto) has six unary calls:

| RPC | Behaviour |
| --- | --- |
| `Register` | Returns a new client ID (named `uuid`, actually a random integer) with reputation 100 and funds of 250 |
| `Subscribe` | Checks that the ID is registered |
| `GetLastBlock` | Returns the latest block, starting with a genesis block |
| `AddTransaction` | Moves 1 to 100 units between two registered clients |
| `BakeBlock` | Makes the caller the current baker if there are pending transactions and no other baker |
| `ConfirmBake` | Mines the block and gives the baker 1 reputation and 50 funds; any other registered client loses 1 reputation and 150 funds; unregistered IDs get an error |

Every 30 seconds the server also mines a block if a baker has not confirmed. That client stays the baker, so no one else can bake until it runs `confirmbake`. The game ends, and the server exits, when the client with the highest reputation has more than 1000 in funds at one of these checks.

## Requirements

Go 1.23 or later (`go.mod` selects toolchain 1.24.1). `protoc` is only needed to regenerate the code.

## Run

```bash
git clone https://github.com/charafzellou/grpc-golang-template.git
cd grpc-golang-template
go run ./server
```

`make run-server` does the same.

In a second terminal:

```bash
go run ./client -method register
go run ./client -method subscribe -uuid <id>
go run ./client -method getlastblock
go run ./client -method addtransaction -uuid <id> -receiver <other-id>
go run ./client -method bakeblock -uuid <id>
go run ./client -method confirmbake -uuid <id>
```

`-method` defaults to `register`. `make run-client` runs that default.

`addtransaction` sends 10 units from `-uuid` to `-receiver`, so register two clients first. Baking needs a pending transaction.

The server listens on port 50051 on all interfaces; the client connects to `localhost:50051`. The connection has no TLS and no authentication.

## Regenerate the protobuf code

Install `protoc`, then:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0
export PATH="$PATH:$(go env GOPATH)/bin"
make gen
```

On Debian or Ubuntu, `make install` installs `protoc` and both plugins (it uses `sudo apt`); and `make gen` finds the plugins in `$(go env GOPATH)/bin`.

## Project structure

```
proto/    service definition and generated Go code
server/   gRPC server and game rules
client/   command line client
Makefile  install, gen, run-server, run-client
```

## Licence

[GNU Affero General Public License v3.0](LICENSE).
