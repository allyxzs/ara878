.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara878-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara878 demo

grafico:
	./bin/ara878 grafico assets/grafico.svg

serve:
	./bin/ara878 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara878 grafico /tmp/ara878-grafico-check.svg
	diff assets/grafico.svg /tmp/ara878-grafico-check.svg
	./bin/ara878 demo > /dev/null
	./bin/ara878 analisar exemplo/set-demo.json > /dev/null

clean:
	rm -f bin/.ara878-bin
