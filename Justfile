# notes — terminal-first notes CLI
# Available recipes: `just` (list), `just build`, `just install`, `just vet`, `just test`, `just fmt`

bin := "notes"
version := "v0.1.0"

# list available recipes
default:
    @just --list

# build the binary into ./notes
build:
    go build -ldflags="-s -w" -o {{bin}} .

# install to ~/bin/notes
install: build
    mkdir -p "$HOME/bin"
    cp {{bin}} "$HOME/bin/notes"
    chmod +x "$HOME/bin/notes"
    @echo "installed to $HOME/bin/notes ({{version}})"

# run go vet
vet:
    go vet ./...

# run tests
test:
    go test ./...

# format all Go sources
fmt:
    gofmt -w .

# build and run vet + tests
check: vet test

# build a release binary with version stamp
release:
    go build -ldflags="-s -w -X main.version={{version}}" -o {{bin}} .