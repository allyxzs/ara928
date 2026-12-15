// ARA 928 — Vida Artificial.
//
// Evolução simulada de criaturinhas digitais num terrário: população com
// genomas de 5 traços, seleção por torneio, cruzamento, mutação e
// elitismo, tudo com seed fixa e só biblioteca padrão do Go. São
// criaturas digitais simuladas — um modelo de brinquedo rotulado, não
// vida de verdade nem previsão biológica.
package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 9280

// Traços do genoma, cada um em [0,1].
var nomesTracos = []string{"velocidade", "tamanho", "metabolismo", "visão", "camuflagem"}

type Genoma [5]float64

// Ambiente define o traço ideal e o peso de cada traço no fitness.
type Ambiente struct {
	Nome       string
	Descricao  string
	Ideal      Genoma
	Pesos      Genoma
	CustoMetab float64 // custo extra de metabolismo × tamanho
}

var ambientes = map[string]Ambiente{
	"floresta": {
		Nome: "floresta", Descricao: "mata fechada: camuflagem e visão valem ouro",
		Ideal: Genoma{0.45, 0.40, 0.45, 0.85, 0.90},
		Pesos: Genoma{0.15, 0.15, 0.15, 0.25, 0.30}, CustoMetab: 0.10,
	},
	"deserto": {
		Nome: "deserto", Descricao: "calor e escassez: metabolismo baixo, corpo pequeno",
		Ideal: Genoma{0.55, 0.25, 0.15, 0.60, 0.55},
		Pesos: Genoma{0.15, 0.20, 0.35, 0.15, 0.15}, CustoMetab: 0.25,
	},
	"tundra": {
		Nome: "tundra", Descricao: "frio longo: corpo grande e metabolismo alto aquecem",
		Ideal: Genoma{0.35, 0.90, 0.85, 0.50, 0.40},
		Pesos: Genoma{0.15, 0.30, 0.30, 0.15, 0.10}, CustoMetab: 0.02,
	},
	"oceano": {
		Nome: "oceano", Descricao: "águas abertas: velocidade manda",
		Ideal: Genoma{0.95, 0.55, 0.60, 0.45, 0.35},
		Pesos: Genoma{0.40, 0.15, 0.20, 0.15, 0.10}, CustoMetab: 0.08,
	},
}

func nomesAmbientes() []string {
	nomes := make([]string, 0, len(ambientes))
	for nome := range ambientes {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)
	return nomes
}

// Fitness em [0,1]: 1 menos 1,6× a distância ponderada ao ideal (o fator
// deixa a seleção enxergar diferenças pequenas), menos o custo
// metabólico declarado do ambiente.
func fitness(g Genoma, amb Ambiente) float64 {
	distancia := 0.0
	for i := range g {
		distancia += amb.Pesos[i] * math.Abs(g[i]-amb.Ideal[i])
	}
	f := 1 - 1.6*distancia - amb.CustoMetab*g[2]*g[1]
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

type Criatura struct {
	Genoma  Genoma  `json:"genoma"`
	Fitness float64 `json:"fitness"`
}

// Estatísticas de uma geração.
type Geracao struct {
	Numero       int     `json:"geracao"`
	Melhor       float64 `json:"melhor"`
	Media        float64 `json:"media"`
	Diversidade  float64 `json:"diversidade"` // desvio médio dos traços
	TracosMedios Genoma  `json:"tracosMedios"`
}

type Resultado struct {
	Ambiente   string     `json:"ambiente"`
	Populacao  int        `json:"populacao"`
	Geracoes   int        `json:"geracoes"`
	Seed       int64      `json:"seed"`
	Historico  []Geracao  `json:"historico"`
	Campeao    Criatura   `json:"campeao"`
	Finalistas []Criatura `json:"finalistas"` // população final ordenada
}

func limitar(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func estatisticas(numero int, pop []Criatura) Geracao {
	g := Geracao{Numero: numero}
	soma := 0.0
	for _, c := range pop {
		soma += c.Fitness
		if c.Fitness > g.Melhor {
			g.Melhor = c.Fitness
		}
		for i := range c.Genoma {
			g.TracosMedios[i] += c.Genoma[i] / float64(len(pop))
		}
	}
	g.Media = soma / float64(len(pop))
	desvio := 0.0
	for _, c := range pop {
		for i := range c.Genoma {
			desvio += math.Abs(c.Genoma[i] - g.TracosMedios[i])
		}
	}
	g.Diversidade = desvio / float64(len(pop)*len(nomesTracos))
	return g
}

// Evoluir roda o algoritmo genético determinístico: torneio de 3,
// cruzamento uniforme, mutação gaussiana (σ=0,08, 25% por traço) e
// elitismo dos 2 melhores.
func Evoluir(ambiente string, populacao, geracoes int, seed int64) (Resultado, error) {
	amb, ok := ambientes[ambiente]
	if !ok {
		return Resultado{}, fmt.Errorf("ambiente desconhecido %q (use %s)",
			ambiente, strings.Join(nomesAmbientes(), ", "))
	}
	if populacao < 4 || populacao > 500 {
		return Resultado{}, fmt.Errorf("população deve estar entre 4 e 500 (recebido: %d)", populacao)
	}
	if geracoes < 1 || geracoes > 500 {
		return Resultado{}, fmt.Errorf("gerações deve estar entre 1 e 500 (recebido: %d)", geracoes)
	}
	rng := rand.New(rand.NewSource(seed))
	pop := make([]Criatura, populacao)
	for i := range pop {
		for j := range pop[i].Genoma {
			pop[i].Genoma[j] = rng.Float64()
		}
		pop[i].Fitness = fitness(pop[i].Genoma, amb)
	}
	res := Resultado{Ambiente: ambiente, Populacao: populacao, Geracoes: geracoes, Seed: seed}
	ordenar := func(p []Criatura) {
		sort.SliceStable(p, func(a, b int) bool { return p[a].Fitness > p[b].Fitness })
	}
	ordenar(pop)
	res.Historico = append(res.Historico, estatisticas(0, pop))

	torneio := func() Criatura {
		melhor := pop[rng.Intn(len(pop))]
		for k := 0; k < 2; k++ {
			candidata := pop[rng.Intn(len(pop))]
			if candidata.Fitness > melhor.Fitness {
				melhor = candidata
			}
		}
		return melhor
	}

	for gen := 1; gen <= geracoes; gen++ {
		nova := make([]Criatura, 0, populacao)
		nova = append(nova, pop[0], pop[1]) // elitismo
		for len(nova) < populacao {
			pai, mae := torneio(), torneio()
			var filho Genoma
			for j := range filho {
				if rng.Float64() < 0.5 {
					filho[j] = pai.Genoma[j]
				} else {
					filho[j] = mae.Genoma[j]
				}
				if rng.Float64() < 0.25 {
					filho[j] = limitar(filho[j] + rng.NormFloat64()*0.08)
				}
			}
			nova = append(nova, Criatura{Genoma: filho, Fitness: fitness(filho, amb)})
		}
		pop = nova
		ordenar(pop)
		res.Historico = append(res.Historico, estatisticas(gen, pop))
	}
	res.Campeao = pop[0]
	res.Finalistas = pop
	return res, nil
}

func textoGenoma(g Genoma) string {
	partes := make([]string, len(nomesTracos))
	for i, nome := range nomesTracos {
		partes[i] = fmt.Sprintf("%s %.2f", nome, g[i])
	}
	return strings.Join(partes, " · ")
}

// Texto determinístico do resultado (CLI).
func (r Resultado) Texto() string {
	amb := ambientes[r.Ambiente]
	var b strings.Builder
	fmt.Fprintf(&b, "terrário: ambiente %s (%s)\n", amb.Nome, amb.Descricao)
	fmt.Fprintf(&b, "população %d · %d gerações · seed %d\n", r.Populacao, r.Geracoes, r.Seed)
	marcos := []int{0, len(r.Historico) / 4, len(r.Historico) / 2, 3 * len(r.Historico) / 4, len(r.Historico) - 1}
	vistos := map[int]bool{}
	for _, idx := range marcos {
		if vistos[idx] {
			continue
		}
		vistos[idx] = true
		g := r.Historico[idx]
		fmt.Fprintf(&b, "  geração %3d: melhor %.3f · média %.3f · diversidade %.3f\n",
			g.Numero, g.Melhor, g.Media, g.Diversidade)
	}
	fmt.Fprintf(&b, "campeão (fitness %.3f): %s\n", r.Campeao.Fitness, textoGenoma(r.Campeao.Genoma))
	ultima := r.Historico[len(r.Historico)-1]
	fmt.Fprintf(&b, "traços médios finais: %s\n", textoGenoma(ultima.TracosMedios))
	return b.String()
}

// Demo determinística: floresta, 60 criaturas, 40 gerações, seed 42.
func Demo() Resultado {
	res, err := Evoluir("floresta", 60, 40, 42)
	if err != nil {
		panic(err)
	}
	return res
}

func DemoTexto() string {
	var b strings.Builder
	b.WriteString("ARA 928 — Vida Artificial (criaturas digitais simuladas, modelo de brinquedo)\n")
	b.WriteString("Evolução de verdade no algoritmo, vida de mentirinha no terrário.\n\n")
	b.WriteString(Demo().Texto())
	b.WriteString("\nCompare ambientes: ./bin/ara928 evoluir --ambiente deserto\n")
	b.WriteString("Tudo local e determinístico: mesma seed, mesma evolução.\n")
	return b.String()
}
