.PHONY: check tools-check wiki

check: tools-check wiki

tools-check:
	go vet -C tools ./...
	go test -C tools ./...
	go build -C tools -o /dev/null ./...

wiki:
	go run -C tools ./cmd/wikigen --strict --out site
