default:
    @just --list

# generate templ components
gen:
    go tool templ generate

# run the server
run: gen
    go run .

# live reload templ + go
dev:
    go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ."

build: gen
    go build -o bin/app .

fmt:
    go tool templ fmt .
    go fmt ./...

tidy:
    go mod tidy

clean:
    rm -rf bin *_templ.go app.db
