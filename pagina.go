package main

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// paginaHTML: a torre de controle. À esquerda a cabine da torre com
// radar girando e o quadro de voos; à direita, uma pista de pouso
// por pessoa (asfalto escuro, faixa central tracejada, cabeceira
// listrada), com aviões-cartas estacionados. Abaixo, o plano de voo
// em JSON editável que chama POST /api/rotear.
func paginaHTML() string {
	caixa := caixaDemo()
	rel, _ := rotear(caixa)
	caixaJSON, _ := json.MarshalIndent(caixa, "", "  ")

	// Agrupa destinos por pessoa preservando a ordem do relatório.
	porPessoa := map[string][]Destino{}
	for _, d := range rel.Destinos {
		porPessoa[d.Pessoa] = append(porPessoa[d.Pessoa], d)
	}
	var pistas strings.Builder
	for i, c := range rel.PorPessoa {
		fmt.Fprintf(&pistas, `<section class="pista"><div class="cab-pista"><span class="num-pista">%02d</span><strong>%s</strong><span class="contagem">%d pouso(s)</span></div><div class="asfalto">`,
			(i+1)*9, html.EscapeString(c.Chave), c.Total)
		for _, d := range porPessoa[c.Chave] {
			classe := "aviao pri-" + d.Prioridade
			if d.Conflito {
				classe += " conflito"
			}
			fmt.Fprintf(&pistas, `<article class="%s" title="%s"><span class="asa">✈</span><div><b>%s</b><small>%s · %s</small></div><span class="selo">%s</span></article>`,
				classe, html.EscapeString(d.Motivo), html.EscapeString(truncar(d.Assunto, 34)),
				html.EscapeString(d.Pasta), html.EscapeString(d.Remetente), html.EscapeString(d.Prioridade))
		}
		pistas.WriteString(`</div></section>`)
	}

	var quadro strings.Builder
	for _, d := range rel.Destinos {
		estado := "pousado"
		if d.RegraID == "" {
			estado = "aguardando triagem"
		}
		if d.Conflito {
			estado = "conflito de rota"
		}
		fmt.Fprintf(&quadro, `<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`,
			html.EscapeString(d.EmailID), html.EscapeString(d.Pessoa),
			html.EscapeString(d.Pasta), estado)
	}

	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 640 · Roteador de E-mails — torre de controle</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Verdana,Geneva,sans-serif;background:#0e2233;color:#eaf4fb}
header{display:flex;gap:22px;align-items:stretch;padding:20px 26px 6px}
.torre{width:150px;flex:none;text-align:center}
.cabine{background:#173a55;border:3px solid #ffd75e;border-radius:10px 10px 4px 4px;padding:10px 6px;position:relative;overflow:hidden}
.radar{width:86px;height:86px;margin:2px auto;border-radius:50%;border:2px solid #57d977;
background:repeating-radial-gradient(circle,#123 0 12px,#1a3d2a 12px 13px);position:relative;overflow:hidden}
.radar::after{content:"";position:absolute;inset:0;background:conic-gradient(from 0deg,rgba(87,217,119,.65),transparent 70deg);animation:varre 4s linear infinite}
@keyframes varre{to{transform:rotate(360deg)}}
.fuste{width:44px;height:74px;margin:0 auto;background:repeating-linear-gradient(#8fa9ba 0 12px,#7590a3 12px 24px);clip-path:polygon(18% 0,82% 0,100% 100%,0 100%)}
.base-torre{font-family:monospace;font-size:12px;color:#ffd75e;letter-spacing:2px}
h1{margin:4px 0 6px;font-size:27px}h1 .num{color:#ffd75e}
.sub{color:#b9d4e8;max-width:640px;line-height:1.5;margin:0}
.placar{font-family:monospace;background:#081826;border:1px solid #2b5878;border-radius:8px;padding:10px 14px;margin-top:12px;display:inline-block}
main{display:grid;grid-template-columns:340px 1fr;gap:20px;padding:16px 26px 30px}
@media(max-width:900px){main{grid-template-columns:1fr}}
.quadro{background:#081826;border:2px solid #2b5878;border-radius:10px;padding:14px}
.quadro h2{margin:0 0 10px;font-size:15px;letter-spacing:2px;color:#ffd75e;font-family:monospace}
table{width:100%;border-collapse:collapse;font-family:monospace;font-size:12.5px}
td{padding:6px 4px;border-bottom:1px dashed #2b5878}
.pista{margin-bottom:16px}
.cab-pista{display:flex;gap:12px;align-items:baseline;margin-bottom:4px}
.num-pista{font-family:monospace;font-weight:bold;background:#f4f7f9;color:#12222f;padding:2px 8px;border-radius:3px}
.contagem{color:#9fc0d8;font-size:13px}
.asfalto{background:#2e3b45;border-radius:6px;padding:14px 14px 14px 54px;position:relative;display:flex;flex-wrap:wrap;gap:10px;min-height:74px}
.asfalto::before{content:"";position:absolute;left:16px;top:0;bottom:0;width:22px;
background:repeating-linear-gradient(#f4f7f9 0 14px,transparent 14px 28px);opacity:.85}
.asfalto::after{content:"";position:absolute;left:54px;right:10px;top:50%;border-top:4px dashed #f4f7f9;opacity:.35}
.aviao{position:relative;z-index:1;display:flex;gap:9px;align-items:center;background:#fdfdf8;color:#17242e;border-radius:22px 6px 6px 22px;padding:8px 12px 8px 10px;box-shadow:0 3px 0 rgba(0,0,0,.35);max-width:360px}
.aviao .asa{font-size:20px;color:#1d6fb8}
.aviao b{display:block;font-size:13px}.aviao small{color:#54646f;font-size:11.5px}
.selo{font-family:monospace;font-size:11px;padding:2px 7px;border-radius:9px;background:#dfe9ef}
.pri-alta .selo{background:#f6c9c0;color:#8c2410}.pri-baixa .selo{background:#d3ecd9;color:#175c2c}
.conflito{outline:3px solid #e05252}
.plano{grid-column:1/-1;background:#102c42;border:1px solid #2b5878;border-radius:10px;padding:16px}
textarea{width:100%;height:220px;background:#081826;color:#cfe8d8;border:1px solid #2b5878;border-radius:8px;font-family:monospace;font-size:12.5px;padding:10px}
button{background:#ffd75e;border:0;border-radius:6px;padding:10px 18px;font-weight:bold;cursor:pointer;margin-top:10px}
pre{background:#081826;border-radius:8px;padding:12px;overflow:auto;font-size:12.5px;max-height:340px}
footer{padding:0 26px 26px;color:#8fb0c6;font-size:13px}
</style></head><body>
<header>
<div class="torre"><div class="cabine"><div class="radar"></div></div><div class="fuste"></div><div class="base-torre">TORRE 640</div></div>
<div><h1><span class="num">ARA 640</span> · Roteador de E-mails</h1>
<p class="sub">E-mails distribuídos à pessoa e pasta certas: regras de remetente, assunto e
palavras autorizam o pouso de cada carta-avião — empate de regras vira conflito de rota,
e quem não tem regra aguarda na pista de triagem.</p>
<div class="placar">` + fmt.Sprintf("%d e-mails · %d roteados · %d sem regra · %d conflitos",
		rel.TotalEmails, rel.Roteados, rel.SemRegra, rel.Conflitos) + `</div></div>
</header>
<main>
<section class="quadro"><h2>QUADRO DE VOOS</h2><table>` + quadro.String() + `</table>
<p style="color:#8fb0c6;font-size:12.5px">Passe o mouse sobre um avião-carta para ver o motivo do pouso (critérios e pontos).</p></section>
<div>` + pistas.String() + `</div>
<section class="plano"><h2 style="margin-top:0">Plano de voo (JSON editável)</h2>
<textarea id="caixa">` + html.EscapeString(string(caixaJSON)) + `</textarea>
<button id="rotear">Autorizar pousos (POST /api/rotear)</button>
<pre id="saida">A demo acima já pousou. Edite regras/e-mails e autorize de novo.</pre></section>
</main>
<footer>Local e privado em 127.0.0.1:6400 — nenhuma caixa postal é acessada e nenhuma
credencial é pedida; o roteamento é sobre os arquivos locais que você entregar.</footer>
<script>
document.getElementById('rotear').addEventListener('click', async () => {
  const saida = document.getElementById('saida');
  try {
    const r = await fetch('/api/rotear', {method:'POST', headers:{'Content-Type':'application/json'},
      body: document.getElementById('caixa').value});
    saida.textContent = JSON.stringify(await r.json(), null, 2);
  } catch (e) { saida.textContent = 'erro: ' + e.message; }
});
</script></body></html>`
}
