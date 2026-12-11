TESTS := $(wildcard hooks/*.test.py)

EVAL_RUNS ?= 3

.PHONY: test eval $(TESTS)

test: $(TESTS)

$(TESTS):
	python3 $@

eval:
	mkdir -p evals/results
	rm -f evals/results/last.json
	claude plugin eval . --scaffold --ablation with-without --no-publish --judge-model sonnet --runs $(EVAL_RUNS) --threshold 0 --json evals/results/last.json
	jq -f evals/baseline.jq evals/results/last.json > evals/results/baseline.json
	mv evals/results/baseline.json evals/baseline.json
