.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1140-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1140 demo
grafico:
	./bin/ara1140 grafico assets/grafico.svg
serve:
	./bin/ara1140 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1140 grafico /tmp/ara1140-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1140-grafico-check.svg
	./bin/ara1140 demo > /dev/null
	./bin/ara1140 analyze exemplo/rotina.json > /dev/null
clean:
	rm -f bin/.ara1140-bin
