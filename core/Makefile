GO ?= go
IMAGE ?= cognitive:local
ARGS ?=
DSH_ROOT ?= ../../harness/deepseek-harness
DSH_NODE ?= node

.PHONY: build test bench web-test vet layout layout-test archive-test test-specs test-specs-report test-specs-test check run image
.PHONY: native
native:
	bash scripts/ensure-cypherlite.sh

build test bench vet eval eval-supabase test-unit test-contract test-integration test-e2e test-industry test-localpack: native

build:
	mkdir -p bin
	CGO_ENABLED=1 $(GO) build -trimpath -o bin/cognitive-server ./cmd/cognitive

test:
	$(GO) test -p 3 -count=1 ./ontology/... ./...

bench:
	$(GO) test -run='^$$' -bench=. -benchmem -benchtime=3x ./ontology/query ./ontology/query/graphwalk ./ontology/oag ./ontology/overlay ./ontology/scenario ./ontology/derivation ./ontology/registry ./ontology/modelcheck ./ontology/store/cypherlite ./ontology/store/sqlite ./foundry/graphreasoning ./aip/logicruntime

web-test:
	pnpm --filter @dintal/web test:unit

.PHONY: eval eval-supabase
eval-supabase:
	$(GO) test -count=1 -v -run '^TestSnapshotObjectSet$$' ./ontology/query
	$(GO) test -count=1 -v -run '^TestRelationLookupReturnsRelations$$' ./ontology/oag
	$(GO) test -count=1 -v -run '^Test(GuaranteeOSSAndOAG|OAGGuaranteeHTTP)$$' ./foundry/graphreasoning ./platform/transport
	$(GO) test -count=1 -run '^TestSupabaseValidityAndAmounts$$' -v ./foundry/objectset
	$(MAKE) eval

eval:
	$(GO) run ./cmd/cog-eval run --suite testing/evals \
		--require commit:EV-REL-01,commit:EV-REL-02,commit:EV-REL-03,commit:EV-OBJLINK-01,preview:EV-EVAL-01,model:EV-MODEL-K04 $(ARGS)

.PHONY: test-unit test-contract test-integration test-e2e test-industry test-localpack
test-unit:
	@packages="$$($(GO) list ./ontology/... ./...)" || exit 1; \
	$(GO) test $$(printf '%s\n' "$$packages" | grep -v '^dintal.io/harvest/testing/')

test-contract:
	$(GO) test -count=1 ./testing/contracts

test-integration:
	$(GO) test -count=1 ./testing/integration

test-e2e:
	$(GO) test -count=1 ./testing/e2e

# Industry acceptance reads the sibling solutions project, never a local copy.
test-industry:
	$(GO) test -count=1 -tags industry ./ontology/loader ./foundry/factingestion ./foundry/pipeline ./foundry/catalog ./aip/logic ./fde/factory

test-localpack:
	$(GO) test -count=1 -tags localpack ./ontology/loader ./foundry/snapshot

vet:
	$(GO) vet ./ontology/... ./...

layout:
	python3 scripts/check_layout.py

layout-test:
	python3 scripts/test_check_layout.py

archive-test:
	python3 scripts/test_archive_helper.py

test-specs:
	python3 scripts/check_test_specs.py

test-specs-report:
	python3 scripts/check_test_specs.py --summary

test-specs-test:
	python3 scripts/test_check_test_specs.py

.PHONY: progress progress-check progress-test
progress:
	node docs/engineering/progress/build.mjs $(ARGS)

progress-check:
	node docs/engineering/progress/build.mjs --check

progress-test:
	node --test docs/engineering/progress/build.test.mjs

check: layout layout-test archive-test test-specs test-specs-test progress-check progress-test web-test vet test build

.PHONY: test-dsh
test-dsh:
	cd "$(DSH_ROOT)" && COGNITIVE_DSH_ROOT="$$PWD" "$(DSH_NODE)" --import "$(CURDIR)/tools/deepseek-harness/dsh-loader.mjs" --import tsx/esm --test "$(CURDIR)/tools/deepseek-harness/reasoning.test.mts" "$(CURDIR)/tools/deepseek-harness/ontology-agent.test.mts"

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
