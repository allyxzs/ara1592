.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1592-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1592 demo
grafico:
	./bin/ara1592 grafico assets/grafico.svg
serve:
	./bin/ara1592 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1592 grafico /tmp/ara1592-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1592-grafico-check.svg
	./bin/ara1592 demo > /dev/null
	./bin/ara1592 explain exemplo/clausula.json > /dev/null
clean:
	rm -f bin/.ara1592-bin
