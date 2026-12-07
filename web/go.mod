// Empty module so `go list ./...`, `go vet ./...` and `go test ./...` at the repo
// root skip web/, including any .go files shipped inside node_modules.
module devloop-web

go 1.22
