# The web screen (React) is built into web/dist and embedded into the binary.
.PHONY: build web test dev

build: web
	go build -o bin/devberth ./cmd/devberth

web:
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web build

test:
	go test ./...
	pnpm --dir web typecheck
	pnpm --dir web lint
	pnpm --dir web test

# Screen with hot reload on :5189, talking to `devberth serve --fg --no-open` on :5190.
dev:
	pnpm --dir web dev
