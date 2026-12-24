# Run product tasks from core so config, model packs and runtime paths stay local.
.DEFAULT_GOAL := build
CORE_TARGETS := eval eval-supabase test-unit test-contract test-integration test-e2e test-industry test-localpack build test bench web-test vet layout layout-test archive-test test-specs test-specs-report test-specs-test check run image \
                progress progress-check progress-test test-dsh onto-model-setup onto-model onto-model-test

.PHONY: $(CORE_TARGETS) web web-check web-build solutions-check solutions-check-local insight-check
$(CORE_TARGETS):
	$(MAKE) -C core $@

web:
	cd core && pnpm dev:web

web-check:
	cd core && pnpm --filter @dintal/web type-check && pnpm --filter @dintal/web test:unit

web-build:
	cd core && pnpm build:prod:web

solutions-check:
	cd solutions && ruby scripts/validate.rb --portable
	cd solutions && python3 -m unittest discover -s scripts -p 'test_*.py'

solutions-check-local: solutions-check
	cd solutions && ruby scripts/validate.rb

insight-check:
	python3 insight/competitors/palantir/案例验证.py
