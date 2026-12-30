GO ?= go
.PHONY: dashboard cli gateway tailnet test

dashboard:
	cd dashboard && npm ci && npm run build

cli: dashboard
	$(GO) build -trimpath -o bin/perchkit ./cmd/perchkit

gateway:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -tags lambda.norpc -ldflags="-s -w" -o bin/bootstrap ./cmd/gateway
	cd bin && zip -q -j -FS gateway.zip bootstrap

tailnet:
	$(GO) build -o bin/perchkit-tailnet ./cmd/tailnet

test:
	$(GO) test ./...
	node --test infra/tests/*.test.cjs
