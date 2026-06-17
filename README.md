# Go CHIP-8 Emulator

Um emulador completo da máquina virtual **CHIP-8** escrito puramente em Go, utilizando a biblioteca **Ebitengine** para renderização gráfica de alta performance e captura de inputs do teclado.

Este projeto replica com precisão o hardware do CHIP-8 dos anos 70, incluindo a gerência de memória (4KB RAM), registradores de 8 e 16 bits, ciclo de busca/execução de instruções (Fetch/Decode/Execute), timers de 60Hz e desenho em tela via operações bitwise (XOR).

---

## Funcionalidades

* **CPU Completa:** Implementação de todos os 35 opcodes originais do CHIP-8.
* **Gráficos Retrô:** Tela monocromática estilizada (verde fósforo) renderizada via hardware com escala ajustável.
* **Teclado Mapeado:** Suporte completo para teclado moderno mapeado nativamente para o keypad original de 16 teclas.
* **Timers Precisos:** Implementação síncrona dos timers de *Delay* e *Som* a 60Hz.

---

## Estrutura do Projeto

O projeto é estruturado de forma simples e modular:
```text
go-chip8/
├── go.mod       # Gerenciador de módulos e dependências do Go
├── cpu.go       # Estrutura do Hardware, RAM e inicialização de fontes
├── opcodes.go   # Interpretador lógico das 35 instruções de CPU
└── main.go      # Loop gráfico principal, captura de input e janela
```
## Instale as dependências (Ebitengine):
```
go mod tidy
```

## Como Executar e Jogar
```
go run . caminhos/para/sua/rom.ch8
```
