# PerryOS: Um Estudo Experimental em Arquitetura de Sistemas Operacionais

## 1. Introdução

O PerryOS é um projeto de sistema operacional experimental e de simulação, concebido com propósitos educacionais. Seu foco principal reside na exploração de conceitos fundamentais de sistemas operacionais, arquitetura de software e organização de baixo nível. A abordagem do PerryOS é distintiva, combinando serviços de sistema desenvolvidos em Go com um núcleo em C, e adotando uma arquitetura orientada a eventos.

Este documento detalha a estrutura, os objetivos, a arquitetura e as tecnologias empregadas no PerryOS, servindo como um guia compreensivo para desenvolvedores e entusiastas de sistemas operacionais.

## 2. Visão Geral do Projeto

O PerryOS não se destina a ser um sistema operacional de uso diário, mas sim uma plataforma robusta para aprendizado e experimentação. Ele ilustra como diversos componentes de um sistema operacional podem interagir de forma eficiente através de um barramento de eventos. A escolha de Go para serviços de alto nível aproveita sua concorrência e robustez, enquanto o C é empregado no núcleo para controle de baixo nível e otimização de recursos.

## 3. Objetivos

Os principais objetivos que guiam o desenvolvimento do PerryOS são:

*   **Aprofundamento em Conceitos de Sistemas Operacionais:** Proporcionar um ambiente prático para o estudo aprofundado do funcionamento interno de sistemas operacionais.
*   **Gerenciamento de Processos e Memória:** Investigar as técnicas e desafios inerentes ao gerenciamento de recursos computacionais.
*   **Comunicação Inter-componentes:** Demonstrar padrões eficazes de comunicação entre módulos distintos de um sistema.
*   **Aplicação de Boas Práticas de Arquitetura:** Implementar princípios de design de software, como a arquitetura hexagonal e a orientação a eventos.
*   **Organização e Modularidade de Código:** Promover uma estrutura de projeto clara, modular e de fácil manutenção.

## 4. Conceitos Abordados

O PerryOS explora uma gama de conceitos essenciais em sistemas operacionais e arquitetura de software:

*   **Estrutura de um Sistema Operacional:** Análise das camadas e componentes típicos de um SO.
*   **Gerenciamento de Processos:** Estudo da criação, agendamento e término de processos.
*   **Gerenciamento de Memória:** Abordagem da alocação, desalocação e proteção de memória.
*   **Sistema de Arquivos:** Embora a implementação completa não seja o foco inicial, a estrutura permite futuras integrações.
*   **Comunicação entre Módulos:** Utilização de um barramento de eventos para promover o desacoplamento entre os componentes.
*   **Organização em Camadas:** Separação clara de responsabilidades entre o núcleo (C) e os serviços (Go).
*   **Arquitetura Orientada a Eventos:** Ênfase na reatividade e escalabilidade através de um modelo de comunicação baseado em eventos.

## 5. Arquitetura do Sistema

O PerryOS emprega uma arquitetura híbrida, combinando as vantagens de diferentes linguagens de programação para otimizar o desempenho e a modularidade. A arquitetura pode ser visualizada no diagrama abaixo:

![Diagrama de Arquitetura do PerryOS](./architecture_dark.png)

### 5.1. Núcleo (Kernel) em C

O núcleo do PerryOS, desenvolvido em C, é projetado para gerenciar operações de baixo nível, como interação com hardware e tratamento de interrupções. Atualmente, os arquivos na pasta `kernel` servem como *placeholders* para futuras implementações, com foco na definição de estruturas, *ports* e *adapters* que permitirão a integração com os serviços de alto nível.

### 5.2. Serviços em Go

Os componentes de sistema de alto nível são implementados em Go, aproveitando a concorrência e a robustez da linguagem. Isso inclui:

*   **Barramento de Eventos (`eventbus`):** Responsável pela comunicação assíncrona entre os serviços. Um exemplo de sua estrutura é:

    ```go
    // services/eventbus/bus.go
    type Bus struct {
        subscribers map[string][]chan Event
        mu          sync.RWMutex
    }

    func (b *Bus) Publish(event Event) {
        b.mu.RLock()
        defer b.mu.RUnlock()
        if chans, ok := b.subscribers[event.Type]; ok {
            for _, ch := range chans {
                go func(c chan Event) {
                    c <- event
                }(ch)
            }
        }
    }
    ```

    ![Código do Event Bus](./code_eventbus_dark.png)

*   **Serviço de Rede (`network`):** Gerencia as operações de rede do sistema.
*   **Daemon Principal (`daemon`):** Orquestra a inicialização e o ciclo de vida dos serviços. Um trecho do `main.go` do daemon demonstra a inicialização dos serviços e a publicação de eventos:

    ```go
    // services/daemon/main.go
    func main() {
        bus := eventbus.NewBus()
        netService := network.NewNetworkService(bus)
        netService.Start()

        bus.Publish(eventbus.Event{
            Type: "system_start",
        })

        for {}
    }
    ```

    ![Código do Daemon](./code_daemon_dark.png)

### 5.3. Arquitetura Hexagonal

O design do PerryOS incorpora princípios da arquitetura hexagonal, visando isolar a lógica de domínio do kernel das preocupações externas. Isso é alcançado através do uso de *ports* e *adapters*, que definem interfaces bem-estruturadas para a interação entre os componentes, promovendo a flexibilidade e a testabilidade.

## 6. Estrutura do Projeto

A organização dos diretórios do PerryOS é apresentada a seguir:

PerryOS/
├── cli/                  # Ferramentas de linha de comando
│   └── perryctl/         # CLI para interagir com o PerryOS (em Go)
├── configs/              # Arquivos de configuração
│   └── gnome/            # Configurações específicas para o ambiente GNOME
│       ├── settings.conf # Configurações Dconf para GNOME
│       └── wallpaper/    # Imagens de papel de parede
├── kernel/               # Componentes do núcleo (kernel) em C
│   ├── adapters/         # Adapters para o kernel
│   ├── core/             # Lógica central do kernel
│   ├── ports/            # Interfaces (ports) do kernel
│   └── Makefile          # Makefile para compilação do kernel
├── scripts/              # Scripts de automação e configuração
│   ├── install_wallpaper.sh # Script para instalar o papel de parede
│   ├── setup_gnome.sh    # Script para configurar o ambiente GNOME
│   └── start_services.sh # Script para iniciar os serviços do PerryOS
├── services/             # Serviços de sistema em Go
│   ├── daemon/           # Daemon principal do sistema
│   ├── eventbus/         # Barramento de eventos para comunicação entre serviços
│   └── network/          # Serviço de rede
├── go.mod                # Módulo Go e dependências
└── README.md             # Este arquivo README

## 7. Tecnologias Empregadas

As principais tecnologias utilizadas no desenvolvimento do PerryOS incluem:

*   **Go:** Linguagem de programação para o desenvolvimento de serviços de sistema e ferramentas CLI, valorizando sua concorrência e desempenho.
*   **C:** Linguagem de programação para o desenvolvimento do núcleo (kernel), permitindo controle de baixo nível e otimização.
*   **Shell Scripting (Bash):** Utilizado para automação de tarefas de configuração e inicialização do sistema.
*   **Git & GitHub:** Ferramentas essenciais para controle de versão e colaboração no projeto.
*   **Dconf:** Empregado para o gerenciamento de configurações do ambiente GNOME.

## 8. Guia de Início Rápido

Para configurar e executar o PerryOS em seu ambiente local, siga as instruções abaixo:

### 8.1. Pré-requisitos

Certifique-se de ter as seguintes ferramentas instaladas em seu sistema:

*   **Git:** Para clonar o repositório.
*   **Go (versão 1.16 ou superior):** Necessário para compilar e executar os serviços em Go.
*   **GCC (ou outro compilador C):** Para a compilação do núcleo (kernel) em C.
*   **Ambiente Linux:** Preferencialmente com GNOME, para testar as configurações de desktop.

### 8.2. Passos de Execução

1.  **Clonar o Repositório:**

    ```bash
    git clone https://github.com/Danilloschwager/PerryOS.git
    cd PerryOS
    ```

2.  **Instalar Dependências Go:**

    ```bash
    go mod tidy
    ```

3.  **Configurar Ambiente GNOME (Opcional ):**

    ```bash
    ./scripts/setup_gnome.sh
    ./scripts/install_wallpaper.sh
    ```

4.  **Iniciar os Serviços do PerryOS:**

    ```bash
    go run services/daemon/main.go &
    go run services/eventbus/bus.go &
    go run services/network/network.go &
    # Alternativamente, utilize o script de inicialização (pode requerer ajustes):
    # ./scripts/start_services.sh
    ```

    *Observação: Os serviços devem ser executados em segundo plano ou em terminais separados para garantir o funcionamento adequado do sistema. O script `start_services.sh` serve como um ponto de partida, mas pode necessitar de adaptações para um gerenciamento de processos mais robusto.*

5.  **Compilar e Utilizar a Ferramenta CLI (`perryctl`):**

    ```bash
    go build -o perryctl cli/perryctl/main.go
    ./perryctl # Execute para visualizar as opções disponíveis
    ```

    *Observação: A funcionalidade do `perryctl` dependerá diretamente da implementação contida no arquivo `cli/perryctl/main.go`.*

## 9. Contribuição

Contribuições para o PerryOS são encorajadas e bem-vindas. Para contribuir, siga as diretrizes abaixo:

1.  Realize um *fork* do repositório.
2.  Crie uma nova *branch* para suas alterações (`git checkout -b feature/sua-feature`).
3.  Implemente suas modificações e adicione testes, se aplicável.
4.  Registre suas alterações com um *commit* descritivo (`git commit -m 'feat: Adiciona nova funcionalidade'`).
5.  Envie suas alterações para a *branch* remota (`git push origin feature/sua-feature`).
6.  Abra um *Pull Request* detalhado, descrevendo as mudanças propostas.

## 10. Considerações Finais

O PerryOS é um projeto em constante evolução, cujo principal objetivo é atuar como um ambiente de aprendizado e experimentação. Sinta-se à vontade para explorar, modificar e adaptar o código para seus próprios estudos e projetos. Em caso de dúvidas ou sugestões, por favor, abra uma *issue* no repositório do GitHub.

⭐ Considerações finais
PerryOS é um projeto voltado para aprendizado e experimentação, ideal para quem deseja entender mais profundamente como funciona um sistema operacional na prática.
---## 💡 Se quiser melhorar ainda maisPosso:- Adaptar exatamente ao seu código (me manda os arquivos)- Traduzir para inglês (ótimo para portfólio)- Deixar mais “nível recrutador” (com badges, imagens, GIFs)- Criar documentação técnica juntoSó me falar 👍::contentReference[oaicite:2]{index=2}
