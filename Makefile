.PHONY: lint mocks-llm

lint:
	golangci-lint run --config .golangci.yml ./...

mocks-llm:
	mockgen --build_flags=--mod=mod -self_package github.com/yvv4git/git-commit-gen/internal/adaptors/llm -package llm -destination internal/adaptors/llm/git_mock.go github.com/yvv4git/git-commit-gen/internal/ports Git
	mockgen --build_flags=--mod=mod -self_package github.com/yvv4git/git-commit-gen/internal/adaptors/llm -package llm -destination internal/adaptors/llm/round_tripper_mock.go net/http RoundTripper
