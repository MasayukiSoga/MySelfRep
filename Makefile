BIN := bin/chat
LDFLAGS := -s -w

.PHONY: build linux run test clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) .

# さくらVPS(x86_64 Linux)向けのビルド。CGO不要なのでどのOSからでもビルドできる。
linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/chat-linux-amd64 .

run: build
	./$(BIN) serve -addr 127.0.0.1:8080 -data ./data

test:
	go test ./...

clean:
	rm -rf bin
