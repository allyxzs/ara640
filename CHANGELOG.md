# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 640 — Roteador de E-mails (Go, só biblioteca
  padrão), família 6xx de Automação & Integrações.
- Regras locais de roteamento por remetente, assunto e palavras sobre
  e-mails locais (JSON ou `.eml` simples), com casamento insensível a
  caixa e acentos e pontuação explicável (remetente 3, assunto 2,
  palavra 1; critérios cumulativos).
- Destino pessoa + pasta + prioridade por e-mail; palavra urgente
  eleva a prioridade para alta com o motivo registrado.
- Detecção de conflito: empate de pontos com destino diferente é
  marcado, com as regras concorrentes listadas; e-mail sem regra vai
  para a pista de triagem, nunca é descartado.
- Relatório de distribuição: totais, roteados, sem regra, conflitos e
  contagens por pessoa, pasta e prioridade.
- Torre de controle em `127.0.0.1:6400`: radar girando, quadro de
  voos, pista de pouso por pessoa com aviões-cartas e plano de voo em
  JSON editável; API com `/api/health`, `/api/demo` e `POST /api/rotear`.
- CLI `demo`, `rotear`, `ler-eml`, `grafico`, `serve`, `--version` e
  `help`; gráfico SVG (painel de pistas) gerado pelo próprio código,
  determinístico byte a byte. Nenhuma caixa postal é acessada e
  nenhuma credencial é pedida.
