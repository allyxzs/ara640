package main

import (
	"fmt"
	"strings"
)

// Demo determinística offline: caixa fictícia fixa, data de
// referência 2026-12-15. Nenhum e-mail real, nenhuma rede.
func caixaDemo() Caixa {
	return Caixa{
		Regras: []Regra{
			{ID: "r1", Nome: "Faturas do banco", RemetenteContem: "bancoexemplo.com.br",
				Palavras: []string{"fatura", "boleto"}, Pessoa: "Marina", Pasta: "Financeiro/Faturas", Prioridade: "media"},
			{ID: "r2", Nome: "Suporte técnico", AssuntoContem: "erro",
				Palavras: []string{"erro", "falha", "sistema"}, Pessoa: "Rafael", Pasta: "Suporte/Chamados", Prioridade: "alta"},
			{ID: "r3", Nome: "Contratos", Palavras: []string{"contrato", "assinatura"},
				Pessoa: "Beatriz", Pasta: "Jurídico/Contratos", Prioridade: "media"},
			{ID: "r4", Nome: "Notas fiscais", Palavras: []string{"nota fiscal", "nf-e"},
				Pessoa: "Marina", Pasta: "Financeiro/Notas", Prioridade: "baixa"},
			{ID: "r5", Nome: "Currículos", AssuntoContem: "currículo",
				Pessoa: "Paulo", Pasta: "RH/Currículos", Prioridade: "baixa"},
			{ID: "r6", Nome: "Propostas comerciais", Palavras: []string{"proposta", "orçamento"},
				Pessoa: "Beatriz", Pasta: "Comercial/Propostas", Prioridade: "media"},
		},
		Emails: []Email{
			{ID: "e1", Remetente: "avisos@bancoexemplo.com.br", Assunto: "Sua fatura fechou",
				Corpo: "A fatura do cartão vence em 20/12. Boleto em anexo.", Data: "2026-12-15"},
			{ID: "e2", Remetente: "cliente@lojaexemplo.com", Assunto: "Erro ao finalizar compra",
				Corpo: "O sistema mostra falha no pagamento desde cedo.", Data: "2026-12-15"},
			{ID: "e3", Remetente: "juridico@parceiroexemplo.com", Assunto: "Contrato de prestação",
				Corpo: "Segue o contrato para assinatura das partes.", Data: "2026-12-15"},
			{ID: "e4", Remetente: "nfe@fornecedorexemplo.com", Assunto: "NF-e 12345 emitida",
				Corpo: "Nota fiscal da compra de material de escritório.", Data: "2026-12-15"},
			{ID: "e5", Remetente: "ana.candidata@exemplo.com", Assunto: "Currículo — analista de dados",
				Corpo: "Tenho experiência com planilhas e relatórios.", Data: "2026-12-15"},
			{ID: "e6", Remetente: "vendas@agenciaexemplo.com", Assunto: "Proposta de campanha",
				Corpo: "Orçamento detalhado da proposta em anexo.", Data: "2026-12-15"},
			{ID: "e7", Remetente: "avisos@bancoexemplo.com.br", Assunto: "URGENTE: fatura com vencimento hoje",
				Corpo: "Regularize o boleto ainda hoje para evitar juros.", Data: "2026-12-15"},
			{ID: "e8", Remetente: "newsletter@revistaexemplo.com", Assunto: "As 10 tendências do ano",
				Corpo: "Edição especial de dezembro.", Data: "2026-12-15"},
		},
	}
}

func rodarDemo() string {
	rel, err := rotear(caixaDemo())
	if err != nil {
		return "erro na demo: " + err.Error() + "\n"
	}
	var b strings.Builder
	b.WriteString("ARA 640 — Roteador de E-mails · demo offline (caixa fictícia, referência 2026-12-15)\n")
	b.WriteString("Torre de controle: cada carta-avião pousa na pista da pessoa e pasta certas.\n\n")
	for _, d := range rel.Destinos {
		regra := d.RegraID
		if regra == "" {
			regra = "—"
		}
		fmt.Fprintf(&b, "  %-3s %-38s → %-8s %-22s [%s] regra %s (%d pts)\n",
			d.EmailID, truncar(d.Assunto, 38), d.Pessoa, d.Pasta, d.Prioridade, regra, d.Pontos)
		if d.Conflito {
			fmt.Fprintf(&b, "      CONFLITO com: %s\n", strings.Join(d.Concorrentes, "; "))
		}
	}
	fmt.Fprintf(&b, "\nDistribuição: %d e-mails · %d roteados · %d sem regra (triagem) · %d conflitos\n",
		rel.TotalEmails, rel.Roteados, rel.SemRegra, rel.Conflitos)
	b.WriteString("Por pessoa: ")
	for i, c := range rel.PorPessoa {
		if i > 0 {
			b.WriteString(" · ")
		}
		fmt.Fprintf(&b, "%s %d", c.Chave, c.Total)
	}
	b.WriteString("\nPor prioridade: ")
	for i, c := range rel.PorPrioridade {
		if i > 0 {
			b.WriteString(" · ")
		}
		fmt.Fprintf(&b, "%s %d", c.Chave, c.Total)
	}
	b.WriteString("\n")
	return b.String()
}

func truncar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
