package main

import (
	"strings"
	"testing"
)

func TestDemoValoresConferidos(t *testing.T) {
	d := demo()
	if !d.SimulacaoLocal {
		t.Fatal("demo deveria ser simulação local")
	}
	// sono 93, movimento 60, hidratação 60, vegetais 60, prevenção 75
	esperados := []int{93, 60, 60, 60, 75}
	for i, p := range d.Pilares {
		if p.Pontos != esperados[i] {
			t.Fatalf("pilar %s = %d, esperado %d", p.ID, p.Pontos, esperados[i])
		}
	}
	if d.PontuacaoGeral != 70 {
		t.Fatalf("geral = %d, esperado 70", d.PontuacaoGeral)
	}
	if d.PilarMaisFraco != "movimento" {
		t.Fatalf("mais fraco = %s", d.PilarMaisFraco)
	}
	if len(d.PlanoSemana) != 7 {
		t.Fatalf("plano com %d dias", len(d.PlanoSemana))
	}
	if !strings.Contains(d.Ressalva, "não diagnostica nem prescreve") {
		t.Fatal("ressalva ausente")
	}
	// 38 anos, feminino: lembrete de colo do útero presente, mama não
	junto := strings.Join(d.LembretesExames, " ")
	if !strings.Contains(junto, "Colo do útero") {
		t.Fatal("lembrete de colo do útero ausente")
	}
	if strings.Contains(junto, "mamografia") {
		t.Fatal("mamografia não deveria aparecer aos 38")
	}
	if !strings.Contains(junto, "há 14 meses") {
		t.Fatal("lembrete de check-up atrasado ausente")
	}
}

func TestDemoDeterministica(t *testing.T) {
	if demo().PontuacaoGeral != demo().PontuacaoGeral ||
		graficoSVG() != graficoSVG() {
		t.Fatal("demo/gráfico não determinísticos")
	}
	if !strings.Contains(graficoSVG(), "pontuação geral 70/100") {
		t.Fatal("gráfico sem o valor da demo")
	}
}

func TestPontosSono(t *testing.T) {
	casos := map[float64]int{8: 100, 7: 100, 9: 100, 3.5: 50, 10: 88, 0: 0}
	for horas, esperado := range casos {
		if got := pontosSono(horas); got != esperado {
			t.Fatalf("sono %v h = %d, esperado %d", horas, got, esperado)
		}
	}
}

func TestPerfilPerfeitoEValidacao(t *testing.T) {
	a, err := avaliar(Perfil{Idade: 55, SexoBiologico: "masculino",
		SonoHoras: 8, MovimentoMinSemana: 200, AguaLitrosDia: 2.5,
		PorcoesVegetaisDia: 6, UltimoCheckupMeses: 3,
		VacinasEmDia: true, NaoFuma: true})
	if err != nil {
		t.Fatal(err)
	}
	if a.PontuacaoGeral != 100 {
		t.Fatalf("geral = %d, esperado 100", a.PontuacaoGeral)
	}
	if !strings.Contains(strings.Join(a.LembretesExames, " "), "colorretal") {
		t.Fatal("lembrete 50+ ausente")
	}
	for _, p := range []Perfil{
		{Idade: 12}, {Idade: 40, SonoHoras: 25},
		{Idade: 40, SexoBiologico: "x"}, {Idade: 40, AguaLitrosDia: -1},
	} {
		if _, err := avaliar(p); err == nil {
			t.Fatalf("perfil inválido aceito: %+v", p)
		}
	}
}

func TestPlanoFocaPilaresFracos(t *testing.T) {
	a, err := avaliar(Perfil{Idade: 30, SonoHoras: 5,
		MovimentoMinSemana: 150, AguaLitrosDia: 2, PorcoesVegetaisDia: 5,
		UltimoCheckupMeses: 2, VacinasEmDia: true, NaoFuma: true})
	if err != nil {
		t.Fatal(err)
	}
	if a.PilarMaisFraco != "sono" {
		t.Fatalf("mais fraco = %s", a.PilarMaisFraco)
	}
	if !strings.Contains(a.PlanoSemana[0], "sono") {
		t.Fatalf("plano não começa pelo pilar fraco: %s", a.PlanoSemana[0])
	}
}
