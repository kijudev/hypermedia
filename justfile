default:
    @just --list

# generate templ components
gen:
    go tool templ generate

# run the server
run: gen
    go run ./cmd/web

# live reload templ + go
dev:
    go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ./cmd/web"

# run the tests
test: gen
    go test ./tests/...

build: gen
    go build -o bin/web ./cmd/web

fmt:
    go tool templ fmt .
    go fmt ./...

tidy:
    go mod tidy

clean:
    rm -rf bin app.db*
    find . -name '*_templ.go' -delete
