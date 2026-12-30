# Flap-Fish

Flap-Fish é um projeto experimental para explorar conceitos de redes neurais e algoritmos genéticos por meio de um jogo inspirado no Flappy Bird. A aplicação oferece dois modos: um modo manual, controlado pelo jogador, e um modo de treinamento no qual agentes chamados **Aliquis** aprendem, ao longo das gerações, a desviar dos canos.

## Visão Geral

Nas versões iniciais, a decisão de pular era calculada por uma fórmula simples baseada em dois coeficientes (`n1` e `n2`), registrados em `results.csv`. Essa abordagem foi substituída por uma rede neural *feed-forward* treinada por evolução populacional: cada **Aliquis** possui sua própria rede, e os pesos do indivíduo mais bem-sucedido são propagados (com mutações) para a geração seguinte.

O arquivo `results.csv` permanece no repositório apenas como registro histórico da versão antiga, é ignorado pelo Git e não é mais gerado pelo código atual.

## Tecnologias Utilizadas

- **Go** (`go 1.27.1` em `go.mod`): linguagem da aplicação.
- **Ebitengine/Ebiten v2**: renderização, entrada do usuário e gerenciamento das janelas.
- **bitmapfont/v4**: exibição dos valores dos nós e dos rótulos do gráfico.
- **.env**: parâmetros de configuração da partida e do treinamento.

## Pré-requisitos

É necessário possuir o Go instalado (versão declarada em `go.mod`) e um ambiente com suporte gráfico para o Ebiten.

Antes da primeira execução, baixe as dependências e verifique a compilação:

```bash
go mod download
go build .
```

## Executando o Jogo

O modo convencional permite controlar o personagem manualmente:

```bash
go run .
```

Pressione **Espaço** para fazer o peixe subir. A partida termina ao colidir com um cano ou com os limites superior/inferior da tela; se o peixe sobreviver por **1 minuto**, morre imediatamente ao atingir esse tempo. Após o fim, pressione **Espaço** novamente para reiniciar.

## Executando o Treinamento

```bash
go run . train
```

O treinamento cria `POPULATION_SIZE` indivíduos (atualmente **150**), cada um com uma rede neural própria. A janela ganha **200 px de altura** adicionais em relação a `SCREEN_HEIGHT` para exibir, na faixa inferior, o painel com a rede neural de um indivíduo vivo (ou do melhor indivíduo): os nós mostram seus valores de ativação e as conexões são desenhadas em verde (peso positivo) ou vermelho (peso negativo).

Ao iniciar o treinamento, `StartScoreGraph` abre **automaticamente uma segunda janela Ebiten** com o gráfico de progressão das gerações. Como o Ebiten v2 permite apenas um `RunGame` por processo, essa janela é executada em um processo separado do próprio binário (com o argumento `graph`) e recarrega `results.json` periodicamente (~a cada 0,3 s) para acompanhar o treinamento em tempo real. Pressione **ESC** ou **Q** nessa janela para fechá-la.

É possível abrir somente a janela do gráfico sem iniciar o treinamento:

```bash
go run . graph
```

Cada indivíduo que completar **1 minuto** sem colidir morre imediatamente (recebendo o bônus `DIED_BY_TIME`), garantindo que a geração avance mesmo que a rede aprenda a sobreviver indefinidamente.

Quando todos os indivíduos morrem, uma nova geração é iniciada automaticamente:

1. O indivíduo com maior pontuação (tempo sobrevivido ajustado pelas punições/bônus de morte) é selecionado e mantido como melhor até agora.
2. A rede do melhor indivíduo é salva em `bestIndividual.json`.
3. O ponto `(geração, pontuação)` é acrescentado a `results.json` por `neural.SaveScore`.
4. Todos os indivíduos da geração seguinte são criados a partir de cópias mutadas da rede do melhor indivíduo.

Ao iniciar o treinamento, o programa tenta carregar `bestIndividual.json`. Se o arquivo não existir ou for inválido, uma rede base com pesos aleatórios entre `-1` e `1` é criada.

O contador de gerações começa em `1` a cada execução do modo `train`.

### Sistema de punição (`punish`)

Foi adicionado o mecanismo de **`punish`**, responsável por punir (ou recompensar) cada **Aliquis** de forma diferente dependendo da morte que ele sofre, fazendo com que os indivíduos sejam selecionados de forma mais efetiva a cada geração.

Em vez de avaliar o indivíduo apenas pelo tempo que permaneceu vivo, a pontuação acumulada durante a sobrevivência recebe um ajuste no momento em que ele morre (ou atinge o tempo limite). A função `collides` (`game/game.go`) retorna o valor de `punish` correspondente à causa da colisão, e `updateIndividuals` o soma diretamente à pontuação (`aliquis.avatar.score`) antes de marcá-lo como morto.

Os valores estão definidos como constantes em `helpers/punish.go`:

| Constante | Motivo | Ajuste na pontuação |
|---|---|---:|
| `DIED_BORDERS` | Morte por colisão com os limites superior ou inferior da tela | `-1000` |
| `DIED_PIPE_COLISION` | Morte por colisão com o cano fora da faixa do vão | `-500` |
| `DIED_MID_PIPE_COLISION` | Morte por colisão com o cano na faixa vertical do vão | `-250` |
| `DIED_BY_TIME` | Sobrevivência até o limite de 1 minuto (recompensa, não punição) | `+1000` |

Dessa forma, morrer na borda penaliza mais do que colidir em um cano, e colidir fora do vão penaliza mais do que atingir a região do vão. Como as punições podem gerar pontuações negativas, `results.json` e a janela do gráfico passam a registrar também esses valores negativos. No modo manual (`go run .`), o valor de `punish` é ignorado.

## Modelo da Rede Neural

A arquitetura é uma rede *feed-forward* totalmente conectada com **3 entradas → 2 neurônios ocultos → 1 saída**, usando a função de ativação sigmoide em cada neurônio.

As entradas são normalizadas para o intervalo `[0, 1]`:

| Entrada | Significado | Normalização |
|---|---|---|
| `Pipe X` | Posição horizontal do próximo cano à frente do peixe | `0 .. SCREEN_WIDTH` |
| `Pipe Y` | Posição vertical do início do vão do próximo cano | `0 .. SCREEN_HEIGHT` |
| `Fish Y` | Posição vertical do peixe | `0 .. SCREEN_HEIGHT` |

A saída (`Jump`) é binária: se o valor da ativação for `>= 0.5`, o indivíduo executa o pulo; caso contrário, continua em queda.

```mermaid
flowchart LR
    PX["Pipe X"] --> H1["Hidden neuron 1"]
    PY["Pipe Y"] --> H1
    FY["Fish Y"] --> H1
    PX --> H2["Hidden neuron 2"]
    PY --> H2
    FY --> H2
    H1 --> OUT["Jump (saída sigmoide)"]
    H2 --> OUT
    OUT -->|">= 0.5"| J["Pular"]
    OUT -->|"< 0.5"| Q["Continuar em queda"]
```

### Evolução e mutação

A cada geração, os pesos de todas as sinapses são copiados da rede do melhor indivíduo e podem receber uma mutação: um valor aleatório uniforme em `[-MUTATION_TAX, MUTATION_TAX]` é somado ao peso. Na implementação atual, a mutação é aplicada quando o sorteio é `>= MUTATION_CHANCE` — ou seja, aumentar `MUTATION_CHANCE` reduz a proporção de sinapses mutadas.

A função de ativação ainda não possui *bias* (há um comentário indicando esse ponto para implementação futura).

## Visualização e Persistência

| Arquivo | Descrição |
|---|---|
| `bestIndividual.json` | Checkpoint em JSON da melhor rede (nós, valores e pesos das sinapses). É lido no início do treinamento e atualizado a cada geração. |
| `results.json` | Histórico de pontuações por geração, no formato `[[geração, pontuação], ...]`. É gravado a cada nova geração e lido por `neural.LoadScoreGraph` para a janela do gráfico. |

A janela do gráfico (`neural.ScoreGraph`, em `neural/graph.go`) exibe a linha de evolução, os pontos de cada geração, grade com escala automática (incluindo pontuações negativas e linha de referência do zero) e destaque para a melhor pontuação. Quando ainda não há dados, mostra uma mensagem de espera até que `results.json` seja criado pelo treinamento.

## Configuração

Os parâmetros são lidos do arquivo `.env` na raiz do projeto. Variáveis de ambiente com o mesmo nome têm prioridade sobre o arquivo. Todas as chaves precisam estar presentes (em `.env` ou no ambiente), com valores numéricos válidos; caso contrário, o programa encerra listando as configurações inválidas ou ausentes.

| Parâmetro | Configuração atual | Descrição |
|---|---:|---|
| `SCREEN_WIDTH` | `600` | Largura da janela (e da área de jogo) |
| `SCREEN_HEIGHT` | `400` | Altura da área de jogo |
| `GRAVITY_FORCE` | `1` | Incremento de velocidade aplicado pela gravidade |
| `MAX_FALL_SPEED` | `10` | Velocidade máxima de queda |
| `MAX_JUMP_FORCE` | `10` | Limite superior da velocidade de subida |
| `PIPE_SPAWN_DISTANCE` | `500` | Distância para surgimento de novos canos |
| `PIPE_WIDTH` | `50` | Largura dos canos |
| `PIPE_SPACE_SIZE` | `150` | Altura do vão entre os canos |
| `PIPE_SPEED` | `15` | Velocidade horizontal dos canos |
| `MAX_PIPE_AMOUNT` | `5` | Quantidade máxima de canos em tela |
| `MUTATION_CHANCE` | `0.5` | Limiar que define a proporção de sinapses mutadas |
| `MUTATION_TAX` | `1` | Amplitude máxima da mutação aplicada aos pesos |
| `POPULATION_SIZE` | `150` | Quantidade de indivíduos por geração |

## Estrutura do Projeto

| Caminho | Responsabilidade |
|---|---|
| `main.go` | Ponto de entrada; delega a execução para `game.Run` |
| `config/config.go` | Leitura, prioridade de variáveis de ambiente e validação das configurações |
| `game/game.go` | Loop do Ebiten, modos manual/treino/gráfico, colisões e aplicação do `punish`, seleção do melhor indivíduo e gerações |
| `game/player.go` | Estado e física do peixe (gravidade, pulo, inclinação, pontuação) e carregamento do sprite embutido |
| `game/pipes.go` | Geração, movimento, limites de colisão e desenho dos canos |
| `game/aliquis.go` | Agente de treinamento: localização do próximo cano, normalização das entradas e decisão de pulo |
| `game/assets/player.png` | Sprite do personagem (embutido no binário via `go:embed`) |
| `neural/network.go` | Definição da rede 3→2→1, ativação sigmoide, forward pass, criação da rede base e mutação |
| `neural/register.go` | Persistência da melhor rede em `bestIndividual.json`, registro em `results.json` e `LoadScoreGraph` |
| `neural/graph.go` | Painel da rede neural no treinamento e janela Ebiten do gráfico de progressão das gerações |
| `helpers/collision.go` | Retângulo e verificação de interseção |
| `helpers/color.go` | Geração de cores aleatórias para o personagem |
| `helpers/punish.go` | Constantes de punição/recompensa aplicadas à pontuação conforme a causa da morte do Aliquis |
| `bestIndividual.json` | Melhor rede neural salva (versionada no repositório) |
| `results.json` | Histórico de pontuações por geração |

## Licença

Este projeto é distribuído sob os termos da licença MIT. Consulte o arquivo `LICENSE` para mais informações.
