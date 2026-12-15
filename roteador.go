package main

// Núcleo do ARA 640 — Roteador de E-mails.
//
// Regras locais (remetente / assunto / palavras) sobre e-mails locais
// (JSON ou .eml simples) atribuem pessoa + pasta + prioridade a cada
// mensagem, detectam conflito entre regras e montam o relatório de
// distribuição. Nada aqui acessa rede: caixa postal de verdade só
// entraria com URL/credencial declaradas pelo usuário, e esta versão
// nem pede credencial — trabalha sobre arquivos locais exportados.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

type Email struct {
	ID        string `json:"id"`
	Remetente string `json:"remetente"`
	Assunto   string `json:"assunto"`
	Corpo     string `json:"corpo,omitempty"`
	Data      string `json:"data,omitempty"`
}

type Regra struct {
	ID              string   `json:"id"`
	Nome            string   `json:"nome"`
	RemetenteContem string   `json:"remetente_contem,omitempty"`
	AssuntoContem   string   `json:"assunto_contem,omitempty"`
	Palavras        []string `json:"palavras,omitempty"`
	Pessoa          string   `json:"pessoa"`
	Pasta           string   `json:"pasta"`
	Prioridade      string   `json:"prioridade"` // alta | media | baixa
}

type Caixa struct {
	Regras []Regra `json:"regras"`
	Emails []Email `json:"emails"`
}

type Destino struct {
	EmailID      string   `json:"email_id"`
	Assunto      string   `json:"assunto"`
	Remetente    string   `json:"remetente"`
	Pessoa       string   `json:"pessoa"`
	Pasta        string   `json:"pasta"`
	Prioridade   string   `json:"prioridade"`
	RegraID      string   `json:"regra_id,omitempty"`
	RegraNome    string   `json:"regra_nome,omitempty"`
	Pontos       int      `json:"pontos"`
	Conflito     bool     `json:"conflito"`
	Concorrentes []string `json:"concorrentes,omitempty"`
	Motivo       string   `json:"motivo"`
}

type Contagem struct {
	Chave string `json:"chave"`
	Total int    `json:"total"`
}

type Relatorio struct {
	TotalEmails   int        `json:"total_emails"`
	Roteados      int        `json:"roteados"`
	SemRegra      int        `json:"sem_regra"`
	Conflitos     int        `json:"conflitos"`
	PorPessoa     []Contagem `json:"por_pessoa"`
	PorPasta      []Contagem `json:"por_pasta"`
	PorPrioridade []Contagem `json:"por_prioridade"`
	Destinos      []Destino  `json:"destinos"`
}

// normalizar baixa a caixa e tira acentos para casar "Cobrança" com
// "cobranca" sem depender de pacotes externos.
func normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î', 'ï':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		case 'ñ':
			r = 'n'
		}
		if unicode.IsSpace(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

var palavrasUrgentes = []string{"urgente", "vencimento hoje", "prazo hoje", "imediato", "fora do ar"}

func validarCaixa(c Caixa) error {
	if len(c.Regras) == 0 {
		return fmt.Errorf("informe ao menos uma regra de roteamento")
	}
	ids := map[string]bool{}
	for _, r := range c.Regras {
		if strings.TrimSpace(r.ID) == "" {
			return fmt.Errorf("regra sem id")
		}
		if ids[r.ID] {
			return fmt.Errorf("id de regra duplicado: %s", r.ID)
		}
		ids[r.ID] = true
		if strings.TrimSpace(r.Pessoa) == "" || strings.TrimSpace(r.Pasta) == "" {
			return fmt.Errorf("regra %s: pessoa e pasta são obrigatórias", r.ID)
		}
		switch r.Prioridade {
		case "alta", "media", "baixa":
		default:
			return fmt.Errorf("regra %s: prioridade inválida %q (use alta, media ou baixa)", r.ID, r.Prioridade)
		}
		if normalizar(r.RemetenteContem) == "" && normalizar(r.AssuntoContem) == "" && len(r.Palavras) == 0 {
			return fmt.Errorf("regra %s: sem critério (remetente_contem, assunto_contem ou palavras)", r.ID)
		}
	}
	idsEmail := map[string]bool{}
	for _, e := range c.Emails {
		if strings.TrimSpace(e.ID) == "" {
			return fmt.Errorf("e-mail sem id")
		}
		if idsEmail[e.ID] {
			return fmt.Errorf("id de e-mail duplicado: %s", e.ID)
		}
		idsEmail[e.ID] = true
		if strings.TrimSpace(e.Remetente) == "" && strings.TrimSpace(e.Assunto) == "" {
			return fmt.Errorf("e-mail %s: remetente e assunto vazios", e.ID)
		}
	}
	return nil
}

// pontuar devolve (casou, pontos, motivos). Critérios declarados são
// cumulativos (E): remetente vale 3, assunto vale 2, cada palavra
// encontrada no assunto+corpo vale 1. Regra com palavras casa se ao
// menos uma palavra aparece.
func pontuar(r Regra, e Email) (bool, int, []string) {
	pontos := 0
	var motivos []string
	if alvo := normalizar(r.RemetenteContem); alvo != "" {
		if !strings.Contains(normalizar(e.Remetente), alvo) {
			return false, 0, nil
		}
		pontos += 3
		motivos = append(motivos, fmt.Sprintf("remetente contém %q (+3)", r.RemetenteContem))
	}
	if alvo := normalizar(r.AssuntoContem); alvo != "" {
		if !strings.Contains(normalizar(e.Assunto), alvo) {
			return false, 0, nil
		}
		pontos += 2
		motivos = append(motivos, fmt.Sprintf("assunto contém %q (+2)", r.AssuntoContem))
	}
	if len(r.Palavras) > 0 {
		texto := normalizar(e.Assunto + " " + e.Corpo)
		achadas := 0
		for _, p := range r.Palavras {
			if alvo := normalizar(p); alvo != "" && strings.Contains(texto, alvo) {
				achadas++
				pontos++
				motivos = append(motivos, fmt.Sprintf("palavra %q (+1)", p))
			}
		}
		if achadas == 0 {
			return false, 0, nil
		}
	}
	return true, pontos, motivos
}

type candidata struct {
	regra   Regra
	pontos  int
	motivos []string
	ordem   int
}

// rotearUm escolhe a regra vencedora de um e-mail. Vence a maior
// pontuação; empate é resolvido pela ordem declarada, mas se regras
// empatadas apontam para pessoa/pasta diferentes isso é CONFLITO e
// fica registrado com as concorrentes. Regras que casam com pontuação
// menor para outro destino também aparecem como concorrentes, sem
// marcar conflito (a específica venceu a genérica, como deve ser).
func rotearUm(regras []Regra, e Email) Destino {
	var cands []candidata
	for i, r := range regras {
		if ok, pts, motivos := pontuar(r, e); ok {
			cands = append(cands, candidata{r, pts, motivos, i})
		}
	}
	d := Destino{EmailID: e.ID, Assunto: e.Assunto, Remetente: e.Remetente}
	if len(cands) == 0 {
		d.Pessoa, d.Pasta, d.Prioridade = "Triagem", "Entrada/sem-regra", "media"
		d.Motivo = "nenhuma regra casou: fica na pista de triagem para decisão humana"
		return d
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].pontos != cands[j].pontos {
			return cands[i].pontos > cands[j].pontos
		}
		return cands[i].ordem < cands[j].ordem
	})
	v := cands[0]
	d.Pessoa, d.Pasta, d.Prioridade = v.regra.Pessoa, v.regra.Pasta, v.regra.Prioridade
	d.RegraID, d.RegraNome, d.Pontos = v.regra.ID, v.regra.Nome, v.pontos
	d.Motivo = strings.Join(v.motivos, "; ")
	for _, c := range cands[1:] {
		if c.regra.Pessoa == v.regra.Pessoa && c.regra.Pasta == v.regra.Pasta {
			continue
		}
		d.Concorrentes = append(d.Concorrentes,
			fmt.Sprintf("%s → %s/%s (%d pts)", c.regra.ID, c.regra.Pessoa, c.regra.Pasta, c.pontos))
		if c.pontos == v.pontos {
			d.Conflito = true
		}
	}
	if d.Conflito {
		d.Motivo += "; CONFLITO: empate de pontos com destino diferente — venceu a primeira regra declarada, revise as regras"
	}
	// Escalada explicável: palavra urgente no assunto/corpo sobe a
	// prioridade para alta, qualquer que seja a da regra.
	texto := normalizar(e.Assunto + " " + e.Corpo)
	for _, u := range palavrasUrgentes {
		if strings.Contains(texto, u) && d.Prioridade != "alta" {
			d.Prioridade = "alta"
			d.Motivo += fmt.Sprintf("; prioridade elevada para alta por %q", u)
			break
		}
	}
	return d
}

func contar(chaves []string) []Contagem {
	m := map[string]int{}
	for _, k := range chaves {
		m[k]++
	}
	out := make([]Contagem, 0, len(m))
	for k, v := range m {
		out = append(out, Contagem{k, v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Chave < out[j].Chave
	})
	return out
}

func rotear(c Caixa) (Relatorio, error) {
	if err := validarCaixa(c); err != nil {
		return Relatorio{}, err
	}
	rel := Relatorio{TotalEmails: len(c.Emails)}
	var pessoas, pastas, prioridades []string
	for _, e := range c.Emails {
		d := rotearUm(c.Regras, e)
		rel.Destinos = append(rel.Destinos, d)
		if d.RegraID == "" {
			rel.SemRegra++
		} else {
			rel.Roteados++
		}
		if d.Conflito {
			rel.Conflitos++
		}
		pessoas = append(pessoas, d.Pessoa)
		pastas = append(pastas, d.Pasta)
		prioridades = append(prioridades, d.Prioridade)
	}
	rel.PorPessoa = contar(pessoas)
	rel.PorPasta = contar(pastas)
	// Prioridade em ordem fixa alta→media→baixa, não por total.
	ordem := map[string]int{"alta": 0, "media": 1, "baixa": 2}
	rel.PorPrioridade = contar(prioridades)
	sort.Slice(rel.PorPrioridade, func(i, j int) bool {
		return ordem[rel.PorPrioridade[i].Chave] < ordem[rel.PorPrioridade[j].Chave]
	})
	return rel, nil
}

func rotearJSON(dados []byte) (Caixa, Relatorio, error) {
	var c Caixa
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Caixa{}, Relatorio{}, fmt.Errorf("JSON inválido: %w", err)
	}
	rel, err := rotear(c)
	return c, rel, err
}

// lerEML lê um .eml simples: cabeçalhos From/Subject/Date (com
// continuação por indentação) e corpo após a linha em branco.
// Sem decodificação MIME — é o formato de exportação simples.
func lerEML(texto string) (Email, error) {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	cab, corpo, _ := strings.Cut(texto, "\n\n")
	var e Email
	ultimo := ""
	for _, linha := range strings.Split(cab, "\n") {
		if (strings.HasPrefix(linha, " ") || strings.HasPrefix(linha, "\t")) && ultimo != "" {
			valor := " " + strings.TrimSpace(linha)
			switch ultimo {
			case "from":
				e.Remetente += valor
			case "subject":
				e.Assunto += valor
			case "date":
				e.Data += valor
			}
			continue
		}
		nome, valor, ok := strings.Cut(linha, ":")
		if !ok {
			continue
		}
		ultimo = strings.ToLower(strings.TrimSpace(nome))
		valor = strings.TrimSpace(valor)
		switch ultimo {
		case "from":
			e.Remetente = valor
		case "subject":
			e.Assunto = valor
		case "date":
			e.Data = valor
		case "message-id":
			e.ID = strings.Trim(valor, "<> ")
		}
	}
	e.Corpo = strings.TrimSpace(corpo)
	if e.ID == "" {
		e.ID = "eml-1"
	}
	if e.Remetente == "" && e.Assunto == "" {
		return Email{}, fmt.Errorf(".eml sem cabeçalhos From/Subject reconhecíveis")
	}
	return e, nil
}
