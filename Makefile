.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1904-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1904 demo
grafico:
	./bin/ara1904 grafico assets/grafico.svg
serve:
	./bin/ara1904 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1904 grafico /tmp/ara1904-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1904-grafico-check.svg
	./bin/ara1904 demo > /dev/null
	./bin/ara1904 swap exemplo/troca.json > /dev/null
clean:
	rm -f bin/.ara1904-bin
