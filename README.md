# Flap-Fish

Flap-Fish é um projeto experimental desenvolvido para introduzir conceitos de redes neurais por meio de um jogo inspirado no Flappy Bird. O objetivo é comparar o modo controlado pelo jogador com um modo de treinamento populacional no qual agentes chamados **Aliquis** aprendem, ao longo das gerações, a evitar os obstáculos.

## Visão Geral

Nesta primeira versão, a implementação foi construída a partir de ideias próprias sobre redes neurais. O mecanismo de decisão da ação de pular não constitui uma rede neural completa: ele utiliza uma fórmula para aproximar a posição vertical do indivíduo à altura do vão entre os canos.

Os coeficientes utilizados apresentaram variações pouco significativas durante os testes e não produziram um modelo suficientemente eficaz. Mesmo assim, o projeto é um ponto de partida importante para os estudos e será ampliado em futuras versões com uma implementação mais consistente de redes neurais e processos de aprendizagem.

## Tecnologias Utilizadas

- **Go**: linguagem utilizada no desenvolvimento da aplicação.
- **Ebitengine/Ebiten**: biblioteca gráfica para renderização do jogo, entrada do usuário e controle da janela.
- **.env**: arquivo responsável pelas configurações de ambiente da partida.

## Pré-requisitos

É necessário possuir o Go instalado no ambiente. A versão utilizada pelo módulo está declarada no arquivo `go.mod`.

Antes da primeira execução, instale as dependências e confirme que o módulo pode ser compilado:

```bash
go mod download
go build .
```

## Executando o Jogo

O modo convencional permite que o usuário controle o personagem.

```bash
go run .
```

Pressione a tecla **Espaço** para fazer o personagem subir. A partida termina quando o personagem colide com um cano ou com os limites da tela.

## Executando os Treinos

O modo de treinamento inicia uma população definida por `POPULATION_SIZE` (atualmente 150 indivíduos) e permite que o sistema avalie diferentes combinações de coeficientes.

```bash
go run . train
```

Quando todos os indivíduos morrem, a geração é reiniciada automaticamente. O melhor indivíduo da população é utilizado como referência para gerar os indivíduos da próxima geração.

Os coeficientes `n1` e `n2` da melhor geração são registrados no arquivo `results.csv`, criado na raiz do projeto durante a reinicialização de uma geração no modo de treinamento.

## Modelo Atual da Rede Neural

O modelo atual recebe duas posições como entradas:

- `y_individuo`: posição vertical atual do personagem.
- `y_pipe`: posição central do vão disponível no cano.

A diferença entre esses valores é multiplicada pelo coeficiente `n1`. Em seguida, o resultado é comparado com o coeficiente `n2`. Caso o resultado seja maior que `n2`, o personagem executa a ação de pulo.

```mermaid
flowchart LR
    YI["y_individuo"]
    YP["y_pipe"]
    DIF["Diferença: y_individuo - y_pipe"]
    N1["Coeficiente n1"]
    SI["Entrada ponderada: si1"]
    N2["Coeficiente n2"]
    AT["Ativação: si1 > n2"]
    J["Ação: pular"]

    YI --> DIF
    YP --> DIF
    DIF --> N1
    N1 --> SI
    SI --> AT
    N2 --> AT
    AT -->|"Sim"| J
    AT -->|"Não"| X["Ação: continuar em queda"]
```

De forma resumida:

```text
y_individuo
y_pipe
    |
    v
y_individuo - y_pipe
    |
    v
n1 * (y_individuo - y_pipe) = si1
    |
    v
si1 > n2 ?
    |
    +--> Sim: executar pulo
    |
    +--> Não: manter o movimento atual
```

Durante o treinamento, os novos coeficientes são calculados a partir dos melhores valores encontrados e recebem uma mutação definida pela constante `MUTATION_RATE`.

## Configuração

Os parâmetros do jogo podem ser alterados no arquivo `.env`. Variáveis de ambiente com o mesmo nome têm prioridade sobre o arquivo.

| Parâmetro | Configuração atual | Descrição |
|---|---:|---|
| `SCREEN_WIDTH` | `1200` | Largura da janela |
| `SCREEN_HEIGHT` | `600` | Altura da janela |
| `GRAVITY_FORCE` | `1` | Força aplicada pela gravidade |
| `MAX_FALL_SPEED` | `10` | Velocidade máxima de queda |
| `MAX_JUMP_FORCE` | `10` | Velocidade máxima de subida |
| `PIPE_SPAWN_DISTANCE` | `400` | Distância para surgimento de novos canos |
| `PIPE_WIDTH` | `50` | Largura dos canos |
| `PIPE_SPACE_SIZE` | `150` | Altura do espaço entre os canos |
| `PIPE_SPEED` | `10` | Velocidade horizontal dos canos |
| `MAX_PIPE_AMOUNT` | `5` | Quantidade máxima de canos em tela |
| `MUTATION_RATE` | `0.05` | Taxa de mutação dos coeficientes |
| `POPULATION_SIZE` | `150` | Quantidade de indivíduos por geração |

## Estrutura do Projeto

| Caminho | Responsabilidade |
|---|---|
| `main.go` | Ponto de entrada da aplicação |
| `config/` | Leitura e validação das configurações de `.env` |
| `game/` | Estado da partida, jogador, canos, colisões e treinamento |
| `geom/` | Retângulos e verificação de interseção |
| `helpers/` | Utilitários diversos, como geração de cores |
| `game/assets/player.png` | Sprite do personagem (embutido no binário) |
| `results.csv` | Saída gerada pelo modo de treinamento (ignorada pelo Git) |

## Licença

Este projeto é distribuído sob os termos da licença MIT. Consulte o arquivo `LICENSE` para mais informações.
