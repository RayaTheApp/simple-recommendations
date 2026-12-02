.PHONY: test vet fmt demo

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

demo:
	go run ./cmd/demo
