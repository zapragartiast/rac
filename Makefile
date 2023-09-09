GOLANGCI_LINT_VERSION := v2.15.0
NILAWAY_VERSION       := v0.0.0-20260918162853-acb8859b9031
GOVULNCHECK_VERSION   := v1.9.0
GOBIN                 := $(shell go env GOPATH)/bin

.PHONY: build test lint nilaway vuln golden tools check

build:
	go build -o bin/rcp ./cmd/rcp

test:
	go test -race ./...

lint:
	$(GOBIN)/golangci-lint run ./...

nilaway:
	$(GOBIN)/nilaway -include-pkgs=radiant/rac ./...

# Known vulnerabilities in the code rcp calls, its modules and the standard
# library of the Go that runs it. Reads the database at vuln.go.dev.
vuln:
	$(GOBIN)/govulncheck ./...

# Rewrite golden files after an intended change to diagnostics; review the diff.
golden:
	go test ./recipe ./resolve ./backend/tofu ./backend/ansible -update

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install go.uber.org/nilaway/cmd/nilaway@$(NILAWAY_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

check: lint nilaway vuln test
