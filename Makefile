ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "OneGo"
DOCKER_NAME = "OneGo"

include ./hack/hack-cli.mk
include ./hack/hack.mk

# 自定义构建参数
VERSION = v0.0.1
GIT_COMMIT = $(shell git rev-parse --short HEAD)
APP_NAME = "OneGo"

format:
	cd web && npm run format

dist-pro: format
	cd web && if [ -f .env ]; then mv .env .env.example; fi && npm run build

dist-dev: format
	cd web && cp .env.example .env && npm run dev

copy: dist-pro
	mkdir -p resource/public/html/
	rm -rf resource/public/html/dist && cp -r web/dist resource/public/html/

pack: copy
	gf pack resource/public/html/dist internal/packed/data.go -n packed -y

run-pro: pack
	go run main.go

run-dev: dist-dev pack
	go run main.go

build-all: pack
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-amd64-$(VERSION)
	GOOS=linux GOARCH=arm64 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-arm64-$(VERSION)
	GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-armv7-$(VERSION)
	GOOS=darwin GOARCH=arm64 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-darwin-arm64-$(VERSION)

clean-all:
	@rm -f ./bin/*

tidy:
	@go mod tidy

gotest:
	go test -v -count=1 ./...

lint:
	golangci-lint run ./...
lint-mac:
	/Users/qzh/go/bin/golangci-lint run ./...

getapi:
	curl http://10.168.10.230:8000/api.json|jq > web/api.json

