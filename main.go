package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

const versao = "1.0.0"
const portaPadrao = 6400

const ajuda = `ARA 640 — Roteador de E-mails
A torre de controle da caixa de entrada: cada carta-avião pousa na
pista da pessoa e da pasta certas.

Uso:
  ara640 demo                          ensaio determinístico offline (caixa fictícia)
  ara640 rotear <caixa.json>           roteia e-mails locais pelas regras do arquivo
  ara640 ler-eml <mensagem.eml>        lê um .eml simples e mostra o e-mail em JSON
  ara640 grafico [arquivo]             painel de pistas SVG da demo
                                       (padrão: assets/grafico.svg)
  ara640 serve [porta]                 torre de controle web em http://127.0.0.1:6400
  ara640 --version                     mostra a versão
  ara640 help                          esta ajuda

Formato da caixa (JSON): {"regras":[...], "emails":[...]} — cada regra
tem id, nome, critérios (remetente_contem, assunto_contem, palavras)
e destino (pessoa, pasta, prioridade alta|media|baixa).

Tudo local e privado: nenhuma caixa postal é acessada, nenhuma
credencial é pedida. Integração real só existiria com URL/credencial
declaradas por você — esta versão trabalha sobre arquivos exportados.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ara640 %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "rotear":
		if len(args) < 2 {
			falhar(fmt.Errorf("informe o arquivo da caixa (ex.: exemplo/caixa-exemplo.json)"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		_, rel, err := rotearJSON(dados)
		if err != nil {
			falhar(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rel); err != nil {
			falhar(err)
		}
	case "ler-eml":
		if len(args) < 2 {
			falhar(fmt.Errorf("informe o arquivo .eml (ex.: exemplo/mensagem-exemplo.eml)"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		email, err := lerEML(string(dados))
		if err != nil {
			falhar(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(email); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
