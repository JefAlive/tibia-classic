# ⚡ Tibia Classic 7.70 (Pure CIP)

> Servidor clássico Tibia 7.70 baseado nos arquivos originais da CipSoft, encapsulado em containers Docker e gerenciado por uma interface de terminal interativa (TUI).

## 📋 Pré-requisitos

Se você está no **Windows**, o projeto roda através do **WSL 2 (Ubuntu)**.

<details>
<summary><b>👉 Clique aqui se você ainda não tem o WSL 2 instalado</b></summary>

1. Abra o **PowerShell como Administrador** e execute:
   ```powershell
   wsl --install -d Ubuntu
   ```
2. Reinicie o computador.
3. Abra o **Ubuntu** pelo menu Iniciar, defina seu usuário e senha, depois rode esse comando para deixar o sistema atualizado:
   ```bash
   sudo apt update && sudo apt upgrade -y && sudo apt install unzip
   ```
</details>

## 🚀 Instalação Rápida (Passo a Passo)

### 1. Clonar este repositório

Abra o terminal do seu **Ubuntu (WSL)** e clone o projeto:

```bash
git clone https://github.com/JefAlive/tibia-classic.git
```

### 2. Baixar os arquivos hackeados do 7.7

```bash
wget https://download1076.mediafire.com/fl96zgc9bvxguhQPKB2mTdfgNhFY55IV-FJ_qjx-gld6qCXfAjxAzX_JUaXicMx6ewlAYFYKXuXnjSIN2NGIfBE2AOORR_QguhC2FCu2n9sP0WZcsGtVs1GGuAi1U_o_5CGj_UM-utPFDsQ3QYVD0F_K_NQjnZaVV3a5uSWmQCGC9w/yg73thyiv6iveu0/RealTibia77Files.zip
```

### 3. Juntar os arquivos

```bash
unzip RealTibia77Files.zip -d tibia-classic/files/.
```

### 3. Arquivos do Client

- Baixe e instale o [Tibia 7.7](https://www.tibiabr.com/?ddownload=8087) (Link confiável do TibiaBR).
- Depois copie o `Tibia.exe` e coloque dentro da pasta `client/`.

### 4. Iniciar o Painel de Controle

Na raiz do projeto, execute:
```bash
cd tibia-classic
./run.sh
```

> Sempre será esse comando toda vez que você quiser iniciar o painel

O script fará um diagnóstico completo do sistema (*Environment Doctor*), configurará o ambiente Linux e abrirá o **Painel Interativo**:

```text
⚡ TIBIA 7.7 - SERVER RUNNER ⚡
Ambiente: Ubuntu WSL • Docker Compose V2 • Pure CIP 7.7

  🚀 Ligar Servidor
     Inicia o banco de dados, o serviço de login e o mundo do jogo

  🛑 Desligar Servidor
     Desliga o servidor e salva tudo com segurança

  📊 Ver se o Servidor está Online
     Mostra se o banco, login e jogo estão funcionando normalmente

  📜 Ver Mensagens do Servidor (Logs)
     Acompanha o que está acontecendo no jogo, conexões e avisos

  👤 Criar Conta e Personagem
     Cria uma conta nova para jogar (Player) ou administrar (GOD)

  🎮 Configurar Tibia.exe (Client do Jogo)
     Prepara o seu Tibia.exe para conseguir conectar neste servidor

  🔄 Reparar / Reinstalar Servidor
     Restaura as configurações de fábrica e reinstala tudo do zero
```

## 🎮 Como Jogar

1. No menu do `./run.sh`, escolha **`🔨 Instalar Servidor pela Primeira Vez`** (necessário apenas no primeiro uso).
2. Escolha **`🚀 Ligar Servidor`**.
3. Escolha **`🎮 Configurar Tibia.exe`** para gerar o executável `client/Tibia_patched.exe` apontando para o seu servidor.
4. Crie uma conta na opção **`👤 Criar Conta e Personagem`** (ou use a conta de teste abaixo).
5. Abra o arquivo **`client/Tibia_patched.exe`** no seu Windows e faça login!

## 📂 Estrutura do Projeto

```text
tibia-classic/
├── client/           # Executáveis do cliente Tibia (original e patcheado)
├── docker/           # Definições dos containers (Login, QueryManager, Game)
├── files/            # Arquivos binários originais e banco de dados
├── patches/          # Patches de compatibilidade de rede e banco
├── runner/           # Código-fonte da interface de terminal (Go + Bubbletea)
├── scripts/          # Utilitários auxiliares de setup, conta e patch
├── compose.yaml      # Orquestração dos serviços Docker
└── run.sh            # Ponto de entrada com verificação automática de ambiente
```

## 🛠️ Tecnologias Utilizadas

* **Containerização:** Docker & Docker Compose V2
* **Banco de Dados:** MySQL 8.0
* **Interface TUI:** Go, [Bubbletea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) e [Lipgloss](https://github.com/charmbracelet/lipgloss)
* **Ambiente de Execução:** Ubuntu no WSL 2 / Linux Nativo