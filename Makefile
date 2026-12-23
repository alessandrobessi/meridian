.PHONY: fmt vet test bench

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

bench:
bench:
	mkdir -p results/week-001
	bash -o pipefail -c 'go test \
		-run="^$$" \
		-bench="^BenchmarkProcess" \
		-benchmem \
		-benchtime=3s \
		-count=5 \
		-cpu=1 \
		./internal/processor \
		| tee results/week-001/benchmark.txt'