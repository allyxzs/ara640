package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha o painel de pistas da demo: uma pista por
// pessoa, comprimento proporcional aos e-mails recebidos.
// Determinístico byte a byte (ordenação estável do relatório).
func graficoSVG() string {
	rel, _ := rotear(caixaDemo())
	const largura, margem = 880, 170
	altura := 120 + len(rel.PorPessoa)*64 + 40
	maximo := 1
	for _, c := range rel.PorPessoa {
		if c.Total > maximo {
			maximo = c.Total
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#0e2233"/>` + "\n")
	b.WriteString(`<text x="36" y="46" font-family="monospace" font-size="22" fill="#ffd75e">ARA 640 · Roteador de E-mails</text>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="74" font-family="monospace" font-size="14" fill="#b9d4e8">pousos por pessoa na demo — %d e-mails, %d sem regra, %d conflitos</text>`+"\n",
		rel.TotalEmails, rel.SemRegra, rel.Conflitos)
	y := 110
	for _, c := range rel.PorPessoa {
		comp := 90 + (largura-margem-160)*c.Total/maximo
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="monospace" font-size="15" fill="#eaf4fb">%s</text>`+"\n", y+26, html.EscapeString(c.Chave))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="40" fill="#33424f"/>`+"\n", margem, y, comp)
		for x := margem + 14; x < margem+comp-20; x += 42 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="24" height="4" fill="#f4f7f9"/>`+"\n", x, y+18)
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="15" fill="#ffd75e">%d</text>`+"\n", margem+comp+14, y+26, c.Total)
		y += 64
	}
	b.WriteString("</svg>\n")
	return b.String()
}
