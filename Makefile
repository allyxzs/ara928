# ARA 928 — Vida Artificial
.PHONY: build test demo ambientes grafico serve assets check clean

build:
	go build -o bin/.ara928-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara928 demo

ambientes:
	./bin/ara928 ambientes

grafico:
	./bin/ara928 grafico assets/grafico.svg

serve:
	./bin/ara928 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara928 grafico /tmp/ara928-grafico-check.svg
	diff assets/grafico.svg /tmp/ara928-grafico-check.svg
	./bin/ara928 demo > /dev/null

clean:
	rm -f bin/.ara928-bin
