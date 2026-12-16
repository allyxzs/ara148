package main

import (
	"fmt"
	"strings"
)

// Gráfico SVG determinístico: pontos dos pilares na demo.
func graficoSVG() string {
	d := demo()
	altura := 130 + 44*len(d.Pilares)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" "+
		"height=\"%d\" viewBox=\"0 0 760 %d\" font-family=\"Verdana, sans-serif\">\n",
		altura, altura)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#04211f\"/>\n", altura)
	b.WriteString("<text x=\"40\" y=\"46\" font-size=\"23\" fill=\"#eafff3\">" +
		"ARA 148 — Saúde Preventiva</text>\n")
	fmt.Fprintf(&b, "<text x=\"40\" y=\"72\" font-size=\"14\" fill=\"#7fc8bc\">"+
		"demo local: pontuação geral %d/100 · pilares de hábitos</text>\n",
		d.PontuacaoGeral)
	cores := []string{"#a3e635", "#2dd4bf", "#38bdf8", "#84cc16", "#facc15"}
	y := 104
	for i, p := range d.Pilares {
		largura := p.Pontos * 5
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"13\" fill=\"#d9f7ec\">%s</text>\n",
			y+16, p.Titulo)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"%d\" height=\"14\" rx=\"7\" "+
			"fill=\"%s\"/><text x=\"%d\" y=\"%d\" font-size=\"14\" fill=\"#bef264\">%d</text>\n",
			y+22, largura, cores[i%len(cores)], 52+largura, y+34, p.Pontos)
		y += 44
	}
	fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"12\" fill=\"#4f8a80\">"+
		"educacional, não diagnostica nem prescreve · 127.0.0.1:1480</text>\n",
		altura-16)
	b.WriteString("</svg>\n")
	return b.String()
}
