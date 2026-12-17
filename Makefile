.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1024-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1024 demo

grafico:
	./bin/ara1024 grafico assets/grafico.svg

serve:
	./bin/ara1024 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1024 grafico /tmp/ara1024-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1024-grafico-check.svg
	./bin/ara1024 demo > /dev/null
	./bin/ara1024 simulate exemplo/cenario.json > /dev/null

clean:
	rm -f bin/.ara1024-bin
