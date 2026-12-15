package main

import (
	"flag"
	"fmt"
	"os"
)

const ajuda = `ARA 928 — Vida Artificial (criaturas digitais simuladas, só stdlib)

Uso:
  ara928 demo                       demonstração determinística offline
  ara928 evoluir [--ambiente floresta|deserto|tundra|oceano]
                 [--populacao N] [--geracoes N] [--seed N]
  ara928 ambientes                  lista os ambientes e seus ideais
  ara928 grafico [arquivo.svg]      gera o gráfico SVG (padrão: stdout)
  ara928 serve [--porta N]          interface web em http://127.0.0.1:9280
  ara928 --version | --help

Modelo de brinquedo rotulado: genomas de 5 traços, seleção por torneio,
cruzamento uniforme, mutação gaussiana e elitismo, com seed fixa.
Nada sai da máquina.
`

func main() {
	args := os.Args[1:]
	comando := "demo"
	if len(args) > 0 {
		comando = args[0]
		args = args[1:]
	}
	var err error
	switch comando {
	case "--version", "-V", "versao":
		fmt.Println("ara928", versao)
	case "--help", "-h", "ajuda":
		fmt.Print(ajuda)
	case "demo":
		fmt.Print(DemoTexto())
	case "ambientes":
		for _, nome := range nomesAmbientes() {
			amb := ambientes[nome]
			fmt.Printf("%-9s %s\n          ideal: %s\n", amb.Nome, amb.Descricao, textoGenoma(amb.Ideal))
		}
	case "evoluir":
		fs := flag.NewFlagSet("evoluir", flag.ContinueOnError)
		ambiente := fs.String("ambiente", "floresta", "ambiente do terrário")
		populacao := fs.Int("populacao", 60, "tamanho da população")
		geracoes := fs.Int("geracoes", 40, "número de gerações")
		seed := fs.Int64("seed", 42, "seed do sorteio")
		if err = fs.Parse(args); err == nil {
			var res Resultado
			if res, err = Evoluir(*ambiente, *populacao, *geracoes, *seed); err == nil {
				fmt.Print(res.Texto())
			}
		}
	case "grafico":
		svg := GraficoSVG()
		if len(args) > 0 {
			err = os.WriteFile(args[0], []byte(svg), 0o644)
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		porta := fs.Int("porta", portaPadrao, "porta local")
		if err = fs.Parse(args); err == nil {
			err = Servir(*porta)
		}
	default:
		err = fmt.Errorf("comando desconhecido %q\n\n%s", comando, ajuda)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
