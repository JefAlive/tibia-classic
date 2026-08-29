#!/usr/bin/env bash
set -e

# Força compilação 100% Go puro em todo o script
export CGO_ENABLED=0

# Garante que a execução ocorra sempre na raiz do projeto
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_ROOT"

# Cores ANSI
BOLD='\033[1m'
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

RUNNER_DIR="$PROJECT_ROOT/runner"
CACHE_DIR="$PROJECT_ROOT/.cache"
RUNNER_BIN="$CACHE_DIR/tibia-runner"

echo -e "${BOLD}${CYAN}"
echo "  ╔═══════════════════════════════════════════════╗"
echo "  ║     TIBIA 7.7 - LINUX ENVIRONMENT DOCTOR     ║"
echo "  ╚═══════════════════════════════════════════════╝"
echo -e "${NC}"

# ==============================================================================
# 1. Checagem de Sistema e Ferramentas Básicas (unzip, curl, git)
# ==============================================================================
echo -e "${BLUE}[1/5] Verificando Sistema e Ferramentas Básicas...${NC}"
if [ -f /etc/os-release ]; then
    . /etc/os-release
    echo -e "      Detectado: ${BOLD}$NAME ($VERSION_ID)${NC}"
fi

# Instala ferramentas essenciais se não existirem
needed_tools=()

for tool in util-linux-extra unzip unrar curl git build-essential libc6-dev linux-libc-dev; do
    if ! dpkg -s "$tool" &> /dev/null; then
        needed_tools+=("$tool")
    fi
done

if [ ${#needed_tools[@]} -gt 0 ]; then
    echo -e "${YELLOW}      Instalando pacotes essenciais (${needed_tools[*]})...${NC}"
    sudo apt update
    sudo apt install -y "${needed_tools[@]}"
fi
echo -e "${GREEN}✔ Ferramentas essenciais prontas.${NC}"

# ==============================================================================
# 2. Checagem do Docker Engine e Permissões sem Sudo
# ==============================================================================
echo -e "\n${BLUE}[2/5] Verificando Docker Engine...${NC}"

if ! command -v docker &> /dev/null; then
    echo -e "${YELLOW}      Docker não encontrado. Instalando automaticamente via apt...${NC}"
    sudo apt update && sudo apt install -y docker.io
    sudo usermod -aG docker "$USER"
    echo -e "${GREEN}✔ Docker instalado com sucesso!${NC}"
else
    echo -e "${GREEN}✔ Docker CLI encontrado.${NC}"
fi

# Inicia o serviço do Docker caso esteja parado
if ! docker info &> /dev/null; then
    echo -e "${YELLOW}      Iniciando daemon do Docker...${NC}"
    sudo service docker start 2>/dev/null || sudo systemctl start docker 2>/dev/null || true
fi

# Se o usuário foi adicionado ao grupo docker mas a sessão atual ainda não reconhece,
# o comando 'sg docker' assume o grupo imediatamente sem fechar o terminal!
if ! docker info &> /dev/null; then
    if id -nG "$USER" 2>/dev/null | grep -qw "docker"; then
        echo -e "${YELLOW}      Aplicando permissão do grupo Docker na sessão atual...${NC}"
        exec sg docker -c "bash \"$0\" \"$@\""
    else
        sudo usermod -aG docker "$USER"
        echo -e "${YELLOW}      Aplicando permissão do grupo Docker...${NC}"
        exec sg docker -c "bash \"$0\" \"$@\""
    fi
fi
echo -e "${GREEN}✔ Docker Daemon operacional com permissão.${NC}"

# ==============================================================================
# 3. Checagem do Docker Compose V2
# ==============================================================================
echo -e "\n${BLUE}[3/5] Verificando Docker Compose V2...${NC}"
if ! docker compose version &> /dev/null; then
    echo -e "${YELLOW}      Instalando plugin do Docker Compose V2 via apt...${NC}"
    sudo apt update && (sudo apt install -y docker-compose-v2 || sudo apt install -y docker-compose-plugin)
fi
echo -e "${GREEN}✔ Docker Compose V2 disponível: $(docker compose version --short).${NC}"

# ==============================================================================
# 4. Checagem do Go (Golang >= 1.21)
# ==============================================================================
echo -e "\n${BLUE}[4/5] Verificando Go (Golang >= 1.21)...${NC}"

install_or_update_go() {
    echo -e "${YELLOW}      Configurando repositório oficial de backports do Go...${NC}"
    sudo apt update
    sudo apt install -y software-properties-common
    sudo add-apt-repository ppa:longsleep/golang-backports -y
    sudo apt update
    sudo apt install -y golang-go
}

need_go=false

if ! command -v go &> /dev/null; then
    echo -e "${YELLOW}      Compilador Go não encontrado.${NC}"
    need_go=true
else
    GO_MINOR=$(go version 2>/dev/null | awk '{print $3}' | sed 's/go1\.//' | cut -d. -f1)
    if [ -z "$GO_MINOR" ] || [ "$GO_MINOR" -lt 21 ]; then
        echo -e "${YELLOW}      Versão do Go instalada (go1.${GO_MINOR:-?}) é incompatível (< 1.21).${NC}"
        need_go=true
    fi
fi

if [ "$need_go" = true ]; then
    install_or_update_go
fi

echo -e "${GREEN}✔ Go pronto: $(go version | awk '{print $3}').${NC}"

# ==============================================================================
# 5. Compilação Local com CGO_ENABLED=0 (Sem dependência de compilador C)
# ==============================================================================
echo -e "\n${BLUE}[5/5] Verificando Runner (Bubbletea)...${NC}"
mkdir -p "$CACHE_DIR"

rebuild=false
if [ ! -f "$RUNNER_BIN" ]; then
    rebuild=true
elif [ -d "$RUNNER_DIR" ]; then
    for file in "$RUNNER_DIR"/*.go "$RUNNER_DIR"/go.mod "$RUNNER_DIR"/go.sum; do
        if [ -f "$file" ] && [ "$file" -nt "$RUNNER_BIN" ]; then
            rebuild=true
            break
        fi
    done
fi

if [ "$rebuild" = true ]; then
    echo -e "      ${YELLOW}📦 Baixando módulos e compilando em '$RUNNER_DIR'...${NC}"
    (
        cd "$RUNNER_DIR"
        go env -w CGO_ENABLED=0
        go mod tidy
        go build -tags netgo -ldflags="-s -w" -o "$RUNNER_BIN" .
    )
    echo -e "${GREEN}✔ Runner compilado com sucesso!${NC}"
else
    echo -e "${GREEN}✔ Runner pronto em cache.${NC}"
fi

# ==============================================================================
# 6. Inicialização do TUI
# ==============================================================================
echo -e "\n${CYAN}🚀 Abrindo Runner...${NC}\n"
sleep 0.3

exec "$RUNNER_BIN"