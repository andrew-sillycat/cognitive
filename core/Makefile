GO ?= go
IMAGE ?= cognitive:local
ARGS ?=
DSH_ROOT ?= ../../harness/deepseek-harness
DSH_NODE ?= node

.PHONY: build test vet layout layout-test archive-test check run image
build:
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/cognitive-server ./cmd/cognitive

test:
	$(GO) test ./ontology/... ./...

vet:
	$(GO) vet ./ontology/... ./...

layout:
	python3 scripts/check_layout.py

layout-test:
	python3 scripts/test_check_layout.py

archive-test:
	python3 scripts/test_archive_helper.py

check: layout layout-test archive-test vet test build

.PHONY: test-dsh
test-dsh:
	cd "$(DSH_ROOT)" && "$(DSH_NODE)" --import tsx/esm --test "$(CURDIR)/tools/deepseek-harness/reasoning.test.mts"

run: build
	./bin/cognitive-server $(ARGS)

image:
	docker build -f deploy/Dockerfile -t $(IMAGE) .

.PHONY: onto-model-setup onto-model
onto-model-setup:
	python3.11 -m venv tools/onto-model/.venv
	tools/onto-model/.venv/bin/python -m pip install -r tools/onto-model/backend/requirements.txt
	cd tools/onto-model/frontend && npm ci --ignore-scripts && npm run typecheck && npm run build

onto-model:
	cd tools/onto-model/backend && ../.venv/bin/python app.py

.PHONY: onto-model-test
onto-model-test:
	tools/onto-model/.venv/bin/python -m unittest discover -s tools/onto-model/backend -p test_integration.py
