.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara640-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara640 demo

grafico:
	./bin/ara640 grafico assets/grafico.svg

serve:
	./bin/ara640 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara640 grafico /tmp/ara640-grafico-check.svg
	diff assets/grafico.svg /tmp/ara640-grafico-check.svg
	./bin/ara640 demo > /dev/null
	./bin/ara640 rotear exemplo/caixa-exemplo.json > /dev/null
	./bin/ara640 ler-eml exemplo/mensagem-exemplo.eml > /dev/null

clean:
	rm -f bin/.ara640-bin
