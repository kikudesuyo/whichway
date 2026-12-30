.PHONY: init build dev lint gcloud-login

GO111MODULE=on
PROJECT=whichway-494614

init:
	go mod download

build:
	go build -o ./bin/ ./cmd/httpserver/main.go

dev:
	go run ./cmd/httpserver/main.go

lint:
	@type golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./...

gcloud-login:
	gcloud auth application-default set-quota-project ${PROJECT}
