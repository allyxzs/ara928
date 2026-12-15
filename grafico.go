package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, as curvas de fitness
// (melhor e média) e a diversidade da evolução da demo.
func GraficoSVG() string {
	res := Demo()
	const (
		largura, altura = 820, 460
		x0, x1          = 70.0, 780.0
		y0, y1          = 110.0, 380.0
	)
	ponto := func(gen int, valor float64) (float64, float64) {
		x := x0 + (x1-x0)*float64(gen)/float64(res.Geracoes)
		y := y1 - (y1-y0)*valor
		return x, y
	}
	linha := func(extrair func(Geracao) float64, cor string, tracejado bool) string {
		var pts []string
		for _, g := range res.Historico {
			x, y := ponto(g.Numero, extrair(g))
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
		}
		extra := ""
		if tracejado {
			extra = ` stroke-dasharray="5 4"`
		}
		return fmt.Sprintf("<polyline points=\"%s\" fill=\"none\" stroke=\"%s\" stroke-width=\"2.5\"%s/>\n",
			strings.Join(pts, " "), cor, extra)
	}
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"460\" viewBox=\"0 0 820 460\">\n")
	b.WriteString("<rect width=\"820\" height=\"460\" fill=\"#0e1a12\"/>\n")
	b.WriteString("<text x=\"40\" y=\"48\" font-family=\"Georgia,serif\" font-size=\"26\" fill=\"#a8d8a0\">ARA 928 — evolução no terrário</text>\n")
	fmt.Fprintf(&b, "<text x=\"40\" y=\"74\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#7fa884\">Ambiente %s · %d criaturas · %d gerações · seed %d (criaturas digitais simuladas)</text>\n",
		res.Ambiente, res.Populacao, res.Geracoes, res.Seed)
	for _, v := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
		_, y := ponto(0, v)
		fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"%.1f\" x2=\"%.0f\" y2=\"%.1f\" stroke=\"#274434\"/>\n", x0, y, x1, y)
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.1f\" font-family=\"monospace\" font-size=\"12\" fill=\"#7fa884\" text-anchor=\"end\">%.2f</text>\n", x0-8, y+4, v)
	}
	b.WriteString(linha(func(g Geracao) float64 { return g.Melhor }, "#8fd14f", false))
	b.WriteString(linha(func(g Geracao) float64 { return g.Media }, "#4fae8f", false))
	b.WriteString(linha(func(g Geracao) float64 { return g.Diversidade }, "#d9c441", true))
	ultima := res.Historico[len(res.Historico)-1]
	primeira := res.Historico[0]
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"404\" font-family=\"monospace\" font-size=\"13\" fill=\"#7fa884\">geração 0</text>\n", x0)
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"404\" font-family=\"monospace\" font-size=\"13\" fill=\"#7fa884\" text-anchor=\"end\">geração %d</text>\n", x1, res.Geracoes)
	fmt.Fprintf(&b, "<text x=\"40\" y=\"436\" font-family=\"monospace\" font-size=\"14\" fill=\"#8fd14f\">— melhor %.3f → %.3f</text>\n", primeira.Melhor, ultima.Melhor)
	fmt.Fprintf(&b, "<text x=\"300\" y=\"436\" font-family=\"monospace\" font-size=\"14\" fill=\"#4fae8f\">— média %.3f → %.3f</text>\n", primeira.Media, ultima.Media)
	fmt.Fprintf(&b, "<text x=\"540\" y=\"436\" font-family=\"monospace\" font-size=\"14\" fill=\"#d9c441\">- - diversidade %.3f → %.3f</text>\n", primeira.Diversidade, ultima.Diversidade)
	b.WriteString("</svg>\n")
	return b.String()
}
