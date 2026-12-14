.PHONY: build test demo grafico serve assets clean

build:
	go build -o ara492 .

test:
	go vet ./...
	go test ./...

demo:
	go run . demo

grafico:
	go run . grafico

serve:
	go run . serve

assets:
	python3 tools/gerar_assets.py

clean:
	rm -f ara492
