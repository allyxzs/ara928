package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestFitnessIdealEMaximo(t *testing.T) {
	for _, nome := range nomesAmbientes() {
		amb := ambientes[nome]
		f := fitness(amb.Ideal, amb)
		if f < 0.9 || f > 1 {
			t.Errorf("%s: fitness do ideal = %.3f, esperado perto de 1", nome, f)
		}
		// O oposto do ideal tem fitness bem menor.
		var oposto Genoma
		for i := range oposto {
			oposto[i] = 1 - amb.Ideal[i]
		}
		if fitness(oposto, amb) >= f {
			t.Errorf("%s: oposto deveria ter fitness menor que o ideal", nome)
		}
	}
}

func TestEvolucaoMelhoraEDeterministica(t *testing.T) {
	a := Demo()
	b := Demo()
	if a.Campeao != b.Campeao {
		t.Fatal("mesma seed deveria dar o mesmo campeão")
	}
	primeira := a.Historico[0]
	ultima := a.Historico[len(a.Historico)-1]
	if ultima.Melhor <= primeira.Melhor {
		t.Errorf("melhor não melhorou: %.3f → %.3f", primeira.Melhor, ultima.Melhor)
	}
	if ultima.Media <= primeira.Media {
		t.Errorf("média não melhorou: %.3f → %.3f", primeira.Media, ultima.Media)
	}
	if len(a.Historico) != 41 || len(a.Finalistas) != 60 {
		t.Errorf("histórico/finalistas: %d/%d", len(a.Historico), len(a.Finalistas))
	}
	// Elitismo: o melhor nunca piora de uma geração para outra.
	for i := 1; i < len(a.Historico); i++ {
		if a.Historico[i].Melhor < a.Historico[i-1].Melhor {
			t.Fatalf("melhor piorou na geração %d", i)
		}
	}
	// Finalistas ordenados por fitness.
	for i := 1; i < len(a.Finalistas); i++ {
		if a.Finalistas[i].Fitness > a.Finalistas[i-1].Fitness {
			t.Fatal("finalistas fora de ordem")
		}
	}
}

func TestAmbientesLevamACampeoesDiferentes(t *testing.T) {
	floresta, _ := Evoluir("floresta", 60, 40, 42)
	deserto, _ := Evoluir("deserto", 60, 40, 42)
	// Na floresta a camuflagem média final supera a do deserto;
	// no deserto o metabolismo médio final é menor.
	fF := floresta.Historico[len(floresta.Historico)-1].TracosMedios
	fD := deserto.Historico[len(deserto.Historico)-1].TracosMedios
	if fF[4] <= fD[4] {
		t.Errorf("camuflagem floresta %.2f deveria superar deserto %.2f", fF[4], fD[4])
	}
	if fD[2] >= fF[2] {
		t.Errorf("metabolismo deserto %.2f deveria ser menor que floresta %.2f", fD[2], fF[2])
	}
}

func TestEntradasInvalidas(t *testing.T) {
	if _, err := Evoluir("marte", 60, 40, 42); err == nil {
		t.Error("ambiente inválido deveria falhar")
	}
	if _, err := Evoluir("floresta", 2, 40, 42); err == nil {
		t.Error("população pequena demais deveria falhar")
	}
	if _, err := Evoluir("floresta", 60, 0, 42); err == nil {
		t.Error("zero gerações deveria falhar")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if DemoTexto() != DemoTexto() {
		t.Error("demo não determinística")
	}
	if !strings.Contains(DemoTexto(), "campeão") {
		t.Error("demo sem campeão")
	}
	svg := GraficoSVG()
	if svg != GraficoSVG() || !strings.Contains(svg, "evolução no terrário") {
		t.Error("gráfico não determinístico ou incompleto")
	}
}

func TestExemploTerrarioConfereComADemo(t *testing.T) {
	bruto, err := os.ReadFile("exemplo/terrario.json")
	if err != nil {
		t.Fatal(err)
	}
	var params struct {
		Ambiente  string `json:"ambiente"`
		Populacao int    `json:"populacao"`
		Geracoes  int    `json:"geracoes"`
		Seed      int64  `json:"seed"`
	}
	if err := json.Unmarshal(bruto, &params); err != nil {
		t.Fatal(err)
	}
	res, err := Evoluir(params.Ambiente, params.Populacao, params.Geracoes, params.Seed)
	if err != nil {
		t.Fatal(err)
	}
	if res.Campeao != Demo().Campeao {
		t.Error("exemplo/terrario.json deveria reproduzir o campeão da demo")
	}
}
