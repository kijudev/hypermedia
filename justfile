datastar_version := "1.0.5"

default:
    @just --list

# generate templ components
gen:
    go tool templ generate

# run the server
run: gen
    go run ./cmd/web

# create the first admin, or promote a user: just create-admin you@example.com "Your Name"
create-admin email name="Admin": gen
    go run ./cmd/web create-admin {{email}} "{{name}}"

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

# vendor Datastar's client into pkg/ui (bump datastar_version first)
datastar version=datastar_version:
    #!/usr/bin/env bash
    set -euo pipefail
    out=pkg/ui/static/datastar.js
    js=$(curl -fsSL https://cdn.jsdelivr.net/gh/starfederation/datastar@{{version}}/bundles/datastar.js)
    {
        echo "// Datastar {{version}} (https://data-star.dev), vendored by \`just datastar\`."
        grep -v '^//# sourceMappingURL=' <<<"$js"
    } > "$out"

clean:
    rm -rf bin app.db*
    find . -name '*_templ.go' -delete
