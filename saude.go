package main

import (
	"fmt"
	"math"
	"sort"
)

// ARA 148 — Saúde Preventiva: sono, movimento e exames em linguagem
// simples. Conteúdo educacional: não diagnostica nem prescreve.
// Metas genéricas para adultos (referências públicas usuais); o que
// vale para você, quem diz é um profissional de saúde.

const versao = "1.0.0"
const portaPadrao = 1480
const ressalva = "Conteúdo educacional: não diagnostica nem prescreve. " +
	"Metas e lembretes são genéricos para adultos; converse com um " +
	"profissional de saúde sobre o seu caso."

type Perfil struct {
	Idade              int     `json:"idade"`
	SexoBiologico      string  `json:"sexo_biologico"` // "feminino", "masculino" ou ""
	SonoHoras          float64 `json:"sono_horas"`
	MovimentoMinSemana int     `json:"movimento_minutos_semana"`
	AguaLitrosDia      float64 `json:"agua_litros_dia"`
	PorcoesVegetaisDia float64 `json:"porcoes_vegetais_dia"`
	UltimoCheckupMeses int     `json:"ultimo_checkup_meses"`
	VacinasEmDia       bool    `json:"vacinas_em_dia"`
	NaoFuma            bool    `json:"nao_fuma"`
}

type Pilar struct {
	ID       string `json:"id"`
	Titulo   string `json:"titulo"`
	Pontos   int    `json:"pontos"` // 0–100
	Meta     string `json:"meta"`
	Situacao string `json:"situacao"`
	Dica     string `json:"dica"`
}

type Avaliacao struct {
	Agente          string   `json:"agente"`
	Idade           int      `json:"idade"`
	PontuacaoGeral  int      `json:"pontuacao_geral"`
	Faixa           string   `json:"faixa"`
	Pilares         []Pilar  `json:"pilares"`
	PilarMaisFraco  string   `json:"pilar_mais_fraco"`
	LembretesExames []string `json:"lembretes_exames"`
	PlanoSemana     []string `json:"plano_semana"`
	Ressalva        string   `json:"ressalva"`
	SimulacaoLocal  bool     `json:"simulacao_local,omitempty"`
}

func limitar(x float64) int {
	return int(math.Round(math.Max(0, math.Min(100, x))))
}

func situacao(pontos int) string {
	switch {
	case pontos >= 80:
		return "bem cuidado"
	case pontos >= 60:
		return "no caminho"
	case pontos >= 40:
		return "merece atenção"
	default:
		return "comece pequeno"
	}
}

func validar(p Perfil) error {
	if p.Idade < 18 || p.Idade > 120 {
		return fmt.Errorf("idade fora da faixa adulta atendida (18–120): %d", p.Idade)
	}
	if p.SonoHoras < 0 || p.SonoHoras > 24 {
		return fmt.Errorf("sono_horas inválido: %v", p.SonoHoras)
	}
	if p.MovimentoMinSemana < 0 || p.MovimentoMinSemana > 10080 {
		return fmt.Errorf("movimento_minutos_semana inválido: %d", p.MovimentoMinSemana)
	}
	if p.AguaLitrosDia < 0 || p.AguaLitrosDia > 10 {
		return fmt.Errorf("agua_litros_dia inválido: %v", p.AguaLitrosDia)
	}
	if p.PorcoesVegetaisDia < 0 || p.PorcoesVegetaisDia > 20 {
		return fmt.Errorf("porcoes_vegetais_dia inválido: %v", p.PorcoesVegetaisDia)
	}
	if p.UltimoCheckupMeses < 0 || p.UltimoCheckupMeses > 600 {
		return fmt.Errorf("ultimo_checkup_meses inválido: %d", p.UltimoCheckupMeses)
	}
	if p.SexoBiologico != "" && p.SexoBiologico != "feminino" && p.SexoBiologico != "masculino" {
		return fmt.Errorf("sexo_biologico deve ser \"feminino\", \"masculino\" ou vazio")
	}
	return nil
}

// pontosSono: faixa genérica de 7–9 h para adultos.
func pontosSono(horas float64) int {
	switch {
	case horas >= 7 && horas <= 9:
		return 100
	case horas < 7:
		return limitar(horas / 7 * 100)
	default: // acima de 9 também merece olhar (cansaço, qualidade)
		return limitar(100 - (horas-9)*12)
	}
}

func avaliar(p Perfil) (Avaliacao, error) {
	if err := validar(p); err != nil {
		return Avaliacao{}, err
	}
	prevencao := 0
	if p.UltimoCheckupMeses <= 12 {
		prevencao += 50
	} else if p.UltimoCheckupMeses <= 24 {
		prevencao += 25
	}
	if p.VacinasEmDia {
		prevencao += 25
	}
	if p.NaoFuma {
		prevencao += 25
	}
	pilares := []Pilar{
		{ID: "sono", Titulo: "Sono", Pontos: pontosSono(p.SonoHoras),
			Meta: "7 a 9 horas por noite (adulto)",
			Dica: "Horário fixo para deitar e telas longe na última meia hora ajudam mais que “compensar” no fim de semana."},
		{ID: "movimento", Titulo: "Movimento", Pontos: limitar(float64(p.MovimentoMinSemana) / 150 * 100),
			Meta: "150 minutos por semana de atividade moderada",
			Dica: "Caminhada rápida conta: 30 minutos em 5 dias fecham a meta genérica."},
		{ID: "hidratacao", Titulo: "Hidratação", Pontos: limitar(p.AguaLitrosDia / 2 * 100),
			Meta: "cerca de 2 litros de água por dia (varia com corpo e clima)",
			Dica: "Garrafa visível na mesa transforma intenção em gole; sede já é sinal tardio."},
		{ID: "alimentacao", Titulo: "Vegetais no prato", Pontos: limitar(p.PorcoesVegetaisDia / 5 * 100),
			Meta: "5 porções de frutas/legumes/verduras por dia",
			Dica: "Metade do prato de vegetais no almoço já entrega 2 porções sem esforço."},
		{ID: "prevencao", Titulo: "Prevenção em dia", Pontos: prevencao,
			Meta: "check-up anual, vacinas em dia e nada de cigarro",
			Dica: "Agende o check-up junto do aniversário: uma data só para lembrar."},
	}
	soma := 0
	maisFraco := pilares[0]
	for i := range pilares {
		pilares[i].Situacao = situacao(pilares[i].Pontos)
		soma += pilares[i].Pontos
		if pilares[i].Pontos < maisFraco.Pontos {
			maisFraco = pilares[i]
		}
	}
	geral := limitar(float64(soma) / float64(len(pilares)))
	faixa := ""
	switch {
	case geral >= 80:
		faixa = "rotina bem cuidada — mantenha e ajuste fino"
	case geral >= 60:
		faixa = "bom caminho — um pilar por vez"
	case geral >= 40:
		faixa = "atenção gentil — escolha o pilar mais fraco"
	default:
		faixa = "comece pequeno — um hábito de 10 minutos já conta"
	}
	return Avaliacao{
		Agente: "ara148", Idade: p.Idade, PontuacaoGeral: geral, Faixa: faixa,
		Pilares: pilares, PilarMaisFraco: maisFraco.ID,
		LembretesExames: lembretesExames(p),
		PlanoSemana:     planoSemana(pilares),
		Ressalva:        ressalva,
	}, nil
}

// Lembretes genéricos por faixa etária — sempre “converse sobre”,
// nunca prescrição de exame.
func lembretesExames(p Perfil) []string {
	lembretes := []string{
		"Pressão arterial: medir regularmente e anotar os valores.",
		"Vacinas do adulto: conferir tétano (reforço a cada 10 anos), influenza anual e as demais do calendário.",
		"Saúde bucal e visão: revisão periódica mesmo sem dor.",
	}
	switch {
	case p.Idade >= 65:
		lembretes = append(lembretes,
			"A partir dos 65: converse sobre glicemia, colesterol, audição, equilíbrio/quedas e vacinas específicas da idade.")
	case p.Idade >= 50:
		lembretes = append(lembretes,
			"A partir dos 50: converse sobre glicemia, colesterol e rastreamento do câncer colorretal.")
	case p.Idade >= 40:
		lembretes = append(lembretes,
			"A partir dos 40: converse sobre glicemia e colesterol, conforme seu histórico e fatores de risco.")
	default:
		lembretes = append(lembretes,
			"Adulto jovem: glicemia/colesterol entram conforme histórico familiar e fatores de risco — pergunte no check-up.")
	}
	if p.SexoBiologico == "feminino" {
		if p.Idade >= 25 && p.Idade <= 64 {
			lembretes = append(lembretes,
				"Colo do útero: exame preventivo (Papanicolau) na faixa de 25 a 64 anos, na periodicidade orientada.")
		}
		if p.Idade >= 50 && p.Idade <= 69 {
			lembretes = append(lembretes,
				"Mamas: mamografia de rastreamento costuma ser indicada dos 50 aos 69 anos (a cada 2 anos no SUS).")
		}
	}
	if p.SexoBiologico == "masculino" && p.Idade >= 50 {
		lembretes = append(lembretes,
			"Próstata: a partir dos 50, converse sobre riscos e benefícios do rastreamento para decidir junto.")
	}
	if p.UltimoCheckupMeses > 12 {
		lembretes = append(lembretes,
			fmt.Sprintf("Seu último check-up foi há %d meses: vale agendar o próximo.", p.UltimoCheckupMeses))
	}
	return lembretes
}

// Plano de 7 dias focado nos dois pilares mais fracos.
func planoSemana(pilares []Pilar) []string {
	ordenados := append([]Pilar{}, pilares...)
	sort.SliceStable(ordenados, func(i, j int) bool {
		return ordenados[i].Pontos < ordenados[j].Pontos
	})
	acoes := map[string][]string{
		"sono":        {"Deite 30 minutos mais cedo hoje.", "Sem telas na última meia hora antes de dormir."},
		"movimento":   {"Caminhe 20 minutos em ritmo que acelera a respiração.", "Suba escadas e desça um ponto antes: movimento escondido conta."},
		"hidratacao":  {"Deixe uma garrafa de 1 litro visível e termine até o fim da tarde.", "Um copo de água ao acordar e um antes de cada refeição."},
		"alimentacao": {"Metade do prato de vegetais no almoço de hoje.", "Uma fruta no lanche da tarde em vez do ultraprocessado."},
		"prevencao":   {"Confira sua carteira de vacinação e anote o que falta.", "Agende (ou reagende) seu check-up anual."},
	}
	fracos := []string{ordenados[0].ID, ordenados[1].ID}
	dias := []string{"segunda", "terça", "quarta", "quinta", "sexta", "sábado", "domingo"}
	plano := make([]string, 7)
	for i, dia := range dias {
		pilar := fracos[i%2]
		acao := acoes[pilar][(i/2)%len(acoes[pilar])]
		plano[i] = fmt.Sprintf("%s (%s): %s", dia, pilar, acao)
	}
	return plano
}

var perfilDemo = Perfil{
	Idade: 38, SexoBiologico: "feminino", SonoHoras: 6.5,
	MovimentoMinSemana: 90, AguaLitrosDia: 1.2, PorcoesVegetaisDia: 3,
	UltimoCheckupMeses: 14, VacinasEmDia: true, NaoFuma: true,
}

func demo() Avaliacao {
	a, err := avaliar(perfilDemo)
	if err != nil {
		panic(err)
	}
	a.SimulacaoLocal = true
	return a
}
