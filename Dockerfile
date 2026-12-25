FROM golang:1-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends protobuf-compiler
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
WORKDIR /src
COPY . .
RUN protoc --go_out=pb --go_opt=paths=source_relative --go-grpc_out=pb --go-grpc_opt=paths=source_relative siparis.proto
RUN test -f go.mod || go mod init deney
RUN go mod tidy && go build -o /bin/sunucu ./cmd/sunucu && go build -o /bin/istemci ./cmd/istemci
