.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara148-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara148 demo

grafico:
	./bin/ara148 grafico assets/grafico.svg

serve:
	./bin/ara148 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara148 grafico /tmp/ara148-grafico-check.svg
	diff assets/grafico.svg /tmp/ara148-grafico-check.svg
	./bin/ara148 demo > /dev/null
	./bin/ara148 avaliar exemplo/perfil.json > /dev/null

clean:
	rm -f bin/.ara148-bin
