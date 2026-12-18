.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1512-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1512 demo
grafico:
	./bin/ara1512 grafico assets/grafico.svg
serve:
	./bin/ara1512 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1512 grafico /tmp/ara1512-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1512-grafico-check.svg
	./bin/ara1512 demo > /dev/null
	./bin/ara1512 vault exemplo/garantias.json > /dev/null
clean:
	rm -f bin/.ara1512-bin
