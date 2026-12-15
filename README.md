# ARA 640 · Roteador de E-mails

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 640 — torre de controle sobre uma pista de pouso">

**E-mails distribuídos à pessoa e pasta certas** — a torre de controle da
caixa de entrada: cada carta-avião pousa na pista de quem deve cuidar dela.

Parte da família **ARA 6xx — Automação & Integrações**. Local e privado:
roda só na sua máquina, sobre arquivos locais exportados (JSON ou `.eml`
simples). Nenhuma caixa postal é acessada e nenhuma credencial é pedida —
integração real só existiria com URL/credencial declaradas por você, e
esta versão nem isso pede.

## O que faz

- **Regras de roteamento** por remetente (`remetente_contem`), assunto
  (`assunto_contem`) e palavras no assunto+corpo (`palavras`), com
  casamento insensível a caixa e acentos ("cobrança" casa "cobranca").
- **Pontuação explicável**: remetente vale 3, assunto vale 2, cada
  palavra encontrada vale 1; critérios declarados são cumulativos (E).
  A regra mais específica vence a genérica, e o motivo fica registrado.
- **Destino completo**: pessoa + pasta + prioridade (alta/media/baixa).
  Palavra urgente no texto ("urgente", "vencimento hoje"…) eleva a
  prioridade para alta, com o motivo anotado.
- **Conflito de regras detectado**: se duas regras empatam em pontos
  apontando para pessoa/pasta diferentes, o e-mail é marcado como
  conflito (vence a primeira declarada) e as concorrentes aparecem no
  relatório. Regras que perdem por pontuação também são listadas.
- **Sem regra, sem sumiço**: e-mail que nenhuma regra pega vai para a
  pista de triagem (`Triagem` / `Entrada/sem-regra`), nunca é descartado.
- **Relatório de distribuição**: totais, roteados, sem regra, conflitos
  e contagens por pessoa, por pasta e por prioridade.
- **Leitura de `.eml` simples**: cabeçalhos `From`/`Subject`/`Date`/
  `Message-ID` (com continuação indentada) e corpo, convertidos para o
  mesmo formato JSON dos e-mails.

## Demo (saída real, determinística e offline)

```console
$ ./bin/ara640 demo
ARA 640 — Roteador de E-mails · demo offline (caixa fictícia, referência 2026-12-15)
Torre de controle: cada carta-avião pousa na pista da pessoa e pasta certas.

  e1  Sua fatura fechou                      → Marina   Financeiro/Faturas     [media] regra r1 (5 pts)
  e2  Erro ao finalizar compra               → Rafael   Suporte/Chamados       [alta] regra r2 (5 pts)
  e3  Contrato de prestação                  → Beatriz  Jurídico/Contratos     [media] regra r3 (2 pts)
  e4  NF-e 12345 emitida                     → Marina   Financeiro/Notas       [baixa] regra r4 (2 pts)
  e5  Currículo — analista de dados          → Paulo    RH/Currículos          [baixa] regra r5 (2 pts)
  e6  Proposta de campanha                   → Beatriz  Comercial/Propostas    [media] regra r6 (2 pts)
  e7  URGENTE: fatura com vencimento hoje    → Marina   Financeiro/Faturas     [alta] regra r1 (5 pts)
  e8  As 10 tendências do ano                → Triagem  Entrada/sem-regra      [media] regra — (0 pts)

Distribuição: 8 e-mails · 7 roteados · 1 sem regra (triagem) · 0 conflitos
Por pessoa: Marina 3 · Beatriz 2 · Paulo 1 · Rafael 1 · Triagem 1
Por prioridade: alta 2 · media 4 · baixa 2
```

## A torre de controle (interface web)

![print da torre de controle](assets/print.png)

`./bin/ara640 serve` abre a torre em <http://127.0.0.1:6400>: cabine com
radar girando, quadro de voos, uma **pista de pouso por pessoa** (asfalto,
cabeceira listrada, faixa central tracejada) com os aviões-cartas
estacionados — passe o mouse para ver o motivo de cada pouso — e o plano
de voo em JSON editável, que chama `POST /api/rotear`.

![painel de pistas](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```console
./bin/ara640 demo                                # ensaio offline
./bin/ara640 rotear exemplo/caixa-exemplo.json   # roteia sua caixa (JSON)
./bin/ara640 ler-eml exemplo/mensagem-exemplo.eml
./bin/ara640 serve                               # torre em 127.0.0.1:6400
./bin/ara640 grafico                             # regenera assets/grafico.svg
./bin/ara640 --version
```

Formato da caixa:

```json
{
  "regras": [
    {"id": "r1", "nome": "Faturas do banco",
     "remetente_contem": "bancoexemplo.com.br", "palavras": ["fatura", "boleto"],
     "pessoa": "Marina", "pasta": "Financeiro/Faturas", "prioridade": "media"}
  ],
  "emails": [
    {"id": "e1", "remetente": "avisos@bancoexemplo.com.br",
     "assunto": "Sua fatura fechou", "corpo": "Boleto em anexo.", "data": "2026-12-15"}
  ]
}
```

## API JSON (só 127.0.0.1:6400)

| Rota | Método | O que devolve |
| --- | --- | --- |
| `/api/health` | GET | `{"ok":true,"agente":"ara640","porta":6400,...}` |
| `/api/demo` | GET | caixa fictícia + relatório de distribuição |
| `/api/rotear` | POST | corpo `{"regras":[...],"emails":[...]}` → relatório |

## Testes

```console
make check   # go vet + go test + grafico com diff + demo + exemplo + .eml
```

15 testes cobrindo pontuação e especificidade, conflito por empate,
triagem sem regra, acentos, escalada por urgência, validações, leitura
de `.eml`, demo/gráfico determinísticos e o servidor (health, página,
demo, POST e erros). CI em `ubuntu-24.04` roda o mesmo.

## Privacidade

Tudo local: servidor só em `127.0.0.1`, sem rede externa, sem CDN, sem
telemetria, sem credenciais. Os e-mails que você entregar nunca saem
desta máquina — o roteamento é uma decisão calculada sobre arquivos
locais, e mover de verdade na caixa postal continua sendo ação sua.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
