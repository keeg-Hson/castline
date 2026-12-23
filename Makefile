.RECIPEPREFIX = >
.PHONY: all api client sensor mirror test clean

all: api client sensor mirror

api:
> CGO_ENABLED=0 go build -trimpath -o dist/anchor-api ./cmd/anchor-api

client:
> CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/anchor-client ./cmd/anchor-client

sensor:
> CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/anchor-sensor ./cmd/anchor-sensor

mirror:
> CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/graph-mirror ./cmd/graph-mirror

test:
> go test ./...

clean:
> rm -rf dist
