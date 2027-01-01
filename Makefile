# Let protoc find the plugins that `make install` puts in GOPATH.
export PATH := $(PATH):$(shell go env GOPATH)/bin

install:
	@sudo apt update
	@sudo apt install protobuf-compiler -y
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0

gen:
	@protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/main.proto

run-server:
	@go run ./server

run-client:
	@go run client/main.go