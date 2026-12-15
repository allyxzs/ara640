package main

import (
	"strings"
	"testing"
)

func caixaBase() Caixa {
	return Caixa{
		Regras: []Regra{
			{ID: "r1", Nome: "Faturas", RemetenteContem: "banco.com", Palavras: []string{"fatura"},
				Pessoa: "Marina", Pasta: "Financeiro", Prioridade: "media"},
			{ID: "r2", Nome: "Genérica fatura", Palavras: []string{"fatura"},
				Pessoa: "Paulo", Pasta: "Arquivo", Prioridade: "baixa"},
		},
		Emails: []Email{{ID: "e1", Remetente: "avisos@banco.com", Assunto: "Fatura de dezembro"}},
	}
}

func TestRegraEspecificaVenceGenerica(t *testing.T) {
	rel, err := rotear(caixaBase())
	if err != nil {
		t.Fatal(err)
	}
	d := rel.Destinos[0]
	if d.Pessoa != "Marina" || d.Pontos != 4 || d.Conflito {
		t.Fatalf("destino inesperado: %+v", d)
	}
	if len(d.Concorrentes) != 1 {
		t.Fatalf("esperava 1 concorrente registrada: %+v", d.Concorrentes)
	}
}

func TestEmpateComDestinoDiferenteEhConflito(t *testing.T) {
	c := Caixa{
		Regras: []Regra{
			{ID: "a", Palavras: []string{"contrato"}, Pessoa: "Beatriz", Pasta: "Jurídico", Prioridade: "media"},
			{ID: "b", Palavras: []string{"contrato"}, Pessoa: "Paulo", Pasta: "Comercial", Prioridade: "media"},
		},
		Emails: []Email{{ID: "e1", Remetente: "x@exemplo.com", Assunto: "Contrato novo"}},
	}
	rel, err := rotear(c)
	if err != nil {
		t.Fatal(err)
	}
	d := rel.Destinos[0]
	if !d.Conflito || d.Pessoa != "Beatriz" || rel.Conflitos != 1 {
		t.Fatalf("conflito não detectado: %+v", d)
	}
}

func TestEmpateMesmoDestinoNaoEhConflito(t *testing.T) {
	c := Caixa{
		Regras: []Regra{
			{ID: "a", Palavras: []string{"contrato"}, Pessoa: "Beatriz", Pasta: "Jurídico", Prioridade: "media"},
			{ID: "b", Palavras: []string{"contrato"}, Pessoa: "Beatriz", Pasta: "Jurídico", Prioridade: "alta"},
		},
		Emails: []Email{{ID: "e1", Remetente: "x@exemplo.com", Assunto: "Contrato novo"}},
	}
	rel, _ := rotear(c)
	if rel.Destinos[0].Conflito {
		t.Fatalf("mesmo destino não é conflito: %+v", rel.Destinos[0])
	}
}

func TestSemRegraVaiParaTriagem(t *testing.T) {
	c := caixaBase()
	c.Emails = []Email{{ID: "e9", Remetente: "news@revista.com", Assunto: "Tendências"}}
	rel, _ := rotear(c)
	d := rel.Destinos[0]
	if d.Pessoa != "Triagem" || d.Pasta != "Entrada/sem-regra" || rel.SemRegra != 1 {
		t.Fatalf("sem regra deveria ir à triagem: %+v", d)
	}
}

func TestAcentosECaixaIgnorados(t *testing.T) {
	if normalizar("  Cobrança   VENCIDA ") != "cobranca vencida" {
		t.Fatalf("normalizar falhou: %q", normalizar("  Cobrança   VENCIDA "))
	}
	c := Caixa{
		Regras: []Regra{{ID: "r", AssuntoContem: "curriculo", Pessoa: "Paulo", Pasta: "RH", Prioridade: "baixa"}},
		Emails: []Email{{ID: "e1", Remetente: "a@b.com", Assunto: "Currículo atualizado"}},
	}
	rel, _ := rotear(c)
	if rel.Destinos[0].Pessoa != "Paulo" {
		t.Fatalf("acento impediu o casamento: %+v", rel.Destinos[0])
	}
}

func TestPalavraUrgenteElevaPrioridade(t *testing.T) {
	c := caixaBase()
	c.Emails[0].Assunto = "URGENTE: fatura vencendo"
	rel, _ := rotear(c)
	d := rel.Destinos[0]
	if d.Prioridade != "alta" || !strings.Contains(d.Motivo, "prioridade elevada") {
		t.Fatalf("urgência não elevou: %+v", d)
	}
}

func TestCriteriosSaoCumulativos(t *testing.T) {
	// Remetente casa mas a palavra não: regra r1 não casa; r2 também não.
	c := caixaBase()
	c.Emails[0].Assunto = "Extrato do mês"
	rel, _ := rotear(c)
	if rel.Destinos[0].RegraID != "" {
		t.Fatalf("critério cumulativo ignorado: %+v", rel.Destinos[0])
	}
}

func TestValidacoes(t *testing.T) {
	casos := []Caixa{
		{Emails: []Email{{ID: "e1", Remetente: "a@b.com"}}}, // sem regras
		{Regras: []Regra{{ID: "r", Pessoa: "A", Pasta: "P", Prioridade: "media"}}, // sem critério
			Emails: []Email{{ID: "e1", Remetente: "a@b.com"}}},
		{Regras: []Regra{{ID: "r", Palavras: []string{"x"}, Pessoa: "A", Pasta: "P", Prioridade: "urgentíssima"}},
			Emails: []Email{{ID: "e1", Remetente: "a@b.com"}}},
		{Regras: []Regra{
			{ID: "r", Palavras: []string{"x"}, Pessoa: "A", Pasta: "P", Prioridade: "alta"},
			{ID: "r", Palavras: []string{"y"}, Pessoa: "B", Pasta: "Q", Prioridade: "alta"}},
			Emails: []Email{{ID: "e1", Remetente: "a@b.com"}}}, // id duplicado
		{Regras: []Regra{{ID: "r", Palavras: []string{"x"}, Pessoa: "", Pasta: "P", Prioridade: "alta"}},
			Emails: []Email{{ID: "e1", Remetente: "a@b.com"}}}, // sem pessoa
	}
	for i, c := range casos {
		if _, err := rotear(c); err == nil {
			t.Fatalf("caso %d deveria falhar na validação", i)
		}
	}
}

func TestLerEML(t *testing.T) {
	eml := "From: avisos@bancoexemplo.com.br\r\nSubject: Sua fatura\r\n fechou\r\nDate: Tue, 15 Dec 2026 09:00:00 -0300\r\nMessage-ID: <abc123@banco>\r\n\r\nCorpo da mensagem.\r\nSegunda linha.\r\n"
	e, err := lerEML(eml)
	if err != nil {
		t.Fatal(err)
	}
	if e.Remetente != "avisos@bancoexemplo.com.br" || e.Assunto != "Sua fatura fechou" ||
		e.ID != "abc123@banco" || !strings.Contains(e.Corpo, "Segunda linha") {
		t.Fatalf(".eml mal lido: %+v", e)
	}
	if _, err := lerEML("texto solto sem cabeçalho"); err == nil {
		t.Fatal(".eml inválido deveria falhar")
	}
}

func TestDemoDeterministicaEContagens(t *testing.T) {
	a, b := rodarDemo(), rodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	rel, err := rotear(caixaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if rel.TotalEmails != 8 || rel.Roteados != 7 || rel.SemRegra != 1 || rel.Conflitos != 0 {
		t.Fatalf("contagens da demo mudaram: %+v", rel)
	}
	// e7 é fatura urgente: Marina, prioridade elevada para alta.
	for _, d := range rel.Destinos {
		if d.EmailID == "e7" && (d.Pessoa != "Marina" || d.Prioridade != "alta") {
			t.Fatalf("e7 inesperado: %+v", d)
		}
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "Marina") {
		t.Fatal("grafico não determinístico ou sem conteúdo")
	}
}

func TestRotearJSONRejeitaCampoDesconhecido(t *testing.T) {
	if _, _, err := rotearJSON([]byte(`{"regras":[],"emails":[],"surpresa":1}`)); err == nil {
		t.Fatal("campo desconhecido deveria ser rejeitado")
	}
}
