.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1020-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1020 demo
grafico:
	./bin/ara1020 grafico assets/grafico.svg
serve:
	./bin/ara1020 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1020 grafico /tmp/ara1020-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1020-grafico-check.svg
	./bin/ara1020 demo > /dev/null
	./bin/ara1020 monitor exemplo/stations.json > /dev/null
clean:
	rm -f bin/.ara1020-bin
