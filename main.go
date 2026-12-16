package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const ajuda = `ARA 148 Saúde Preventiva — sono, movimento e exames em linguagem simples.

Uso: ara148 <comando> [opções]

Comandos:
  demo                          demonstração offline (perfil fictício fixo)
  avaliar ARQUIVO.json          pilares de hábitos, lembretes e plano da semana
  grafico [ARQUIVO]             gera assets/grafico.svg (ou o caminho dado)
  serve [--porta N]             interface web em 127.0.0.1:1480
  --version / --help

Conteúdo educacional: não diagnostica nem prescreve. Nada sai da máquina.
`

func imprimirJSON(dados any) {
	corpo, _ := json.MarshalIndent(dados, "", "  ")
	fmt.Println(string(corpo))
}

func executar(args []string) error {
	comando := "--help"
	if len(args) > 0 {
		comando = args[0]
	}
	resto := []string{}
	if len(args) > 1 {
		resto = args[1:]
	}
	switch comando {
	case "help", "-h", "--help", "ajuda":
		fmt.Print(ajuda)
	case "--version", "version", "versao":
		fmt.Printf("ara148 %s\n", versao)
	case "demo":
		imprimirJSON(demo())
	case "avaliar":
		if len(resto) < 1 {
			return fmt.Errorf("informe o arquivo .json do perfil")
		}
		bruto, err := os.ReadFile(resto[0])
		if err != nil {
			return fmt.Errorf("não li %s: %w", resto[0], err)
		}
		var p Perfil
		if err := json.Unmarshal(bruto, &p); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		a, err := avaliar(p)
		if err != nil {
			return err
		}
		imprimirJSON(a)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(resto) > 0 {
			destino = resto[0]
		}
		if dir := filepath.Dir(destino); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Printf("gráfico em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		for i := 0; i+1 < len(resto); i++ {
			if resto[i] == "--porta" {
				if n, err := strconv.Atoi(resto[i+1]); err == nil {
					porta = n
				}
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
