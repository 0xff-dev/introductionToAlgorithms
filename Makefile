GO ?= go
RANGE ?=

.PHONY: test test-algorithm test-datastructure test-exercises test-leetcode

test:
	$(GO) test ./...

test-algorithm:
	$(GO) test ./algorithm/...

test-datastructure:
	$(GO) test ./datastructure/...

test-exercises:
	$(GO) test ./exercises/...

test-leetcode:
	$(GO) test $(if $(strip $(RANGE)),./leetcode/$(RANGE),./leetcode/...)
