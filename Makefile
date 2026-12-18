.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1560-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1560 demo
grafico:
	./bin/ara1560 grafico assets/grafico.svg
serve:
	./bin/ara1560 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1560 grafico /tmp/ara1560-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1560-grafico-check.svg
	./bin/ara1560 demo > /dev/null
	./bin/ara1560 plan exemplo/mei.json > /dev/null
clean:
	rm -f bin/.ara1560-bin
