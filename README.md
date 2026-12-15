# ARA 928 — Vida Artificial

![Demonstração do ARA 928](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 928: criaturinha pixelada num terrário de vidro">

> **Evolução, emergência e criaturas digitais — num terrário na sua mesa.**
> O algoritmo genético é de verdade; as criaturinhas são de mentirinha,
> e o rótulo diz isso na cara.

O ARA 928 simula uma população de criaturas digitais com **genomas de 5
traços** (velocidade, tamanho, metabolismo, visão e camuflagem, cada um
em [0, 1]) evoluindo por **seleção por torneio, cruzamento uniforme,
mutação gaussiana e elitismo**, com seed fixa e só a biblioteca padrão
do Go. É um **modelo de brinquedo rotulado**: serve para ver seleção
natural funcionando em miniatura, não é vida real nem previsão biológica.

## O que ele faz

- **4 ambientes declarados** com traço ideal, pesos e custo metabólico
  explícitos: floresta, deserto, tundra e oceano.
- Fitness transparente: `1 − 1,6 × distância ponderada ao ideal − custo
  metabólico × metabolismo × tamanho`, limitado a [0, 1].
- Estatísticas por geração: melhor, média, **diversidade** (desvio médio
  dos traços) e traços médios da população.
- Interface web local: um **terrário de vidro** com criaturinhas
  pixeladas — cor = camuflagem, tamanho = tamanho, olhos = visão — e
  linha do tempo para reproduzir as gerações.
- Tudo determinístico: mesma seed, mesma evolução, byte a byte.

## Exemplos reais (valores da demo)

```console
$ ./bin/ara928 demo
terrário: ambiente floresta (mata fechada: camuflagem e visão valem ouro)
população 60 · 40 gerações · seed 42
  geração   0: melhor 0.886 · média 0.444 · diversidade 0.262
  geração  10: melhor 0.969 · média 0.937 · diversidade 0.031
  geração  20: melhor 0.979 · média 0.945 · diversidade 0.023
  geração  30: melhor 0.980 · média 0.947 · diversidade 0.024
  geração  40: melhor 0.981 · média 0.948 · diversidade 0.024
campeão (fitness 0.981): velocidade 0.45 · tamanho 0.40 · metabolismo 0.45 · visão 0.85 · camuflagem 0.90
```

Repare na diversidade despencando de **0,262 para 0,024**: a seleção
converge a população para perto do ideal da floresta (camuflagem 0,90,
visão 0,85). No deserto, a mesma seed converge para outro corpo:

```console
$ ./bin/ara928 evoluir --ambiente deserto
  geração   0: melhor 0.817 · média 0.438 · diversidade 0.262
  geração  40: melhor 0.988 · média 0.956 · diversidade 0.023
campeão (fitness 0.988): velocidade 0.55 · tamanho 0.25 · metabolismo 0.15 · visão 0.60 · camuflagem 0.55
```

Metabolismo baixo e corpo pequeno vencem onde há escassez — emergência
do modelo, com as regras todas declaradas no código.

![Interface do ARA 928](assets/print.png)

![Gráfico da evolução](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Nenhuma dependência externa.

```bash
./bin/ara928 demo                        # demonstração determinística
./bin/ara928 evoluir --ambiente tundra --populacao 120 --geracoes 80 --seed 7
./bin/ara928 ambientes                   # ambientes e seus ideais
./bin/ara928 grafico assets/grafico.svg  # regenera o gráfico
./bin/ara928 serve                       # http://127.0.0.1:9280
make test                                # testes
```

Os parâmetros da demo também estão em `exemplo/terrario.json`.

## Interface web

`./bin/ara928 serve` sobe o terrário em **http://127.0.0.1:9280** (só
localhost): criaturinhas pixeladas dentro do vidro, seletor de ambiente,
população/gerações/seed, botão de evoluir, reprodução das gerações e
linha do tempo arrastável com melhor/média/diversidade de cada geração.

## API JSON

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara928",...}` |
| `GET /api/demo` | evolução da demo: histórico, campeão e finalistas |
| `GET /api/ambientes` | ambientes, ideais e nomes dos traços |
| `POST /api/evoluir` | corpo `{"ambiente":"deserto","populacao":60,"geracoes":40,"seed":42}` → histórico completo e população final ordenada |

## Testes

```bash
go test ./... -count=1
```

7 testes: fitness do ideal vs. oposto em todos os ambientes, evolução
melhorando e determinística (mesma seed, mesmo campeão; elitismo nunca
piora o melhor), ambientes levando a corpos diferentes (camuflagem na
floresta, metabolismo baixo no deserto), entradas inválidas, demo e
gráfico determinísticos, e o servidor respondendo `/api/health`,
`POST /api/evoluir` e a página do terrário.

## Privacidade

Tudo local e privado: servidor só em `127.0.0.1:9280`, sem rede externa,
sem telemetria, sem dependências. Criaturas digitais simuladas,
rotuladas como modelo de brinquedo na interface e aqui.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
