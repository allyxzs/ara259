.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara259-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara259 demo

grafico:
	./bin/ara259 grafico assets/grafico.svg

serve:
	./bin/ara259 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara259 grafico /tmp/ara259-grafico-check.svg
	diff assets/grafico.svg /tmp/ara259-grafico-check.svg
	./bin/ara259 demo > /dev/null
	./bin/ara259 montar exemplo/guilda.json > /dev/null

clean:
	rm -f bin/.ara259-bin
