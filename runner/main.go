package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Estilos Lipgloss
var (
	appStyle = lipgloss.NewStyle().Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00E5FF")).
			MarginBottom(1)

	headerBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#44475a")).
			Padding(0, 1).
			MarginBottom(1)

	warningBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FFB86C")).
			Foreground(lipgloss.Color("#FFB86C")).
			Padding(0, 1).
			MarginBottom(1)

	footerHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			MarginTop(1)

	spinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00E5FF")).
			Bold(true)
)

type currentView int

const (
	viewMenu currentView = iota
	viewStatus
	viewLogs
)

// Item da Lista do Bubbles
type menuItem struct {
	id          string
	itemTitle   string
	itemDesc    string
	actionTitle string
	cmd         string
	isExit      bool
	isStatus    bool
	isLogs      bool
}

func (i menuItem) Title() string       { return i.itemTitle }
func (i menuItem) Description() string { return i.itemDesc }
func (i menuItem) FilterValue() string { return i.itemTitle + " " + i.itemDesc }

// Mensagens assíncronas do Docker
type statusDataMsg []table.Row
type logsDataMsg string

type model struct {
	view            currentView
	list            list.Model
	spinner         spinner.Model
	statusTable     table.Model
	logsViewport    viewport.Model
	isLoading       bool
	loadingMsg      string
	isSetupComplete bool
	winWidth        int
	winHeight       int
}

func isSetupDone() bool {
	_, err := os.Stat(".setup_complete")
	return err == nil
}

func getMenuItems(setupDone bool) []list.Item {
	if !setupDone {
		return []list.Item{
			menuItem{
				id:          "setup",
				itemTitle:   "🔨 Instalar Servidor pela Primeira Vez",
				itemDesc:    "Prepara e instala todos os arquivos necessários para rodar o jogo",
				actionTitle: "🔨 INSTALAÇÃO INICIAL DO SERVIDOR",
				cmd:         "bash scripts/setup.sh && touch .setup_complete",
			},
			menuItem{
				id:        "exit",
				itemTitle: "❌ Fechar Painel de Controle",
				itemDesc:  "Sai deste menu",
				isExit:    true,
			},
		}
	}

	return []list.Item{
		menuItem{
			id:          "start",
			itemTitle:   "🚀 Ligar Servidor",
			itemDesc:    "Inicia o banco de dados, o serviço de login e o mundo do jogo",
			actionTitle: "🚀 LIGANDO SERVIDOR TIBIA 7.7",
			cmd:         "docker compose up -d",
		},
		menuItem{
			id:          "stop",
			itemTitle:   "🛑 Desligar Servidor",
			itemDesc:    "Desliga o servidor e salva tudo com segurança",
			actionTitle: "🛑 DESLIGANDO SERVIDOR TIBIA 7.7",
			cmd:         "docker compose down",
		},
		menuItem{
			id:        "status",
			itemTitle: "📊 Ver se o Servidor está Online",
			itemDesc:  "Mostra se o banco, login e jogo estão funcionando normalmente",
			isStatus:  true,
		},
		menuItem{
			id:        "logs",
			itemTitle: "📜 Ver Mensagens do Servidor (Logs)",
			itemDesc:  "Acompanha o que está acontecendo no jogo, conexões e avisos",
			isLogs:    true,
		},
		menuItem{
			id:          "create_account",
			itemTitle:   "👤 Criar Conta e Personagem",
			itemDesc:    "Cria uma conta nova para jogar (Player) ou administrar (GOD)",
			actionTitle: "👤 CRIADOR DE CONTAS & PERSONAGENS",
			cmd:         "python3 scripts/create-account.py",
		},
		menuItem{
			id:          "patch_client",
			itemTitle:   "🎮 Configurar Tibia.exe (Client do Jogo)",
			itemDesc:    "Prepara o seu Tibia.exe para conseguir conectar neste servidor",
			actionTitle: "🎮 CONFIGURAÇÃO DO CLIENT TIBIA 7.7",
			cmd:         "python3 scripts/tibia-client-patch.py",
		},
		menuItem{
			id:          "rebuild",
			itemTitle:   "🔄 Reparar / Reinstalar Servidor",
			itemDesc:    "Restaura as configurações de fábrica e reinstala tudo do zero",
			actionTitle: "🔄 REPARANDO / REINSTALANDO O SERVIDOR",
			cmd:         "bash scripts/setup.sh && touch .setup_complete",
		},
		menuItem{
			id:        "exit",
			itemTitle: "❌ Fechar Painel de Controle",
			itemDesc:  "Sai deste menu (o servidor continua rodando se estiver ligado)",
			isExit:    true,
		},
	}
}

func initialModel() model {
	setupDone := isSetupDone()
	items := getMenuItems(setupDone)

	// 1. Inicializa o Bubbles List
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "⚡ TIBIA 7.7 - SERVER RUNNER"
	l.Styles.Title = titleStyle
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)

	// 2. Inicializa o Bubbles Spinner
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	// 3. Inicializa o Bubbles Table (Status)
	columns := []table.Column{
		{Title: "SERVIÇO", Width: 18},
		{Title: "ESTADO", Width: 14},
		{Title: "STATUS DETALHADO", Width: 26},
		{Title: "PORTAS MAPEADAS", Width: 26},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)
	tStyle := table.DefaultStyles()
	tStyle.Header = tStyle.Header.BorderStyle(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#44475a")).Bold(true)
	tStyle.Selected = tStyle.Selected.Foreground(lipgloss.Color("#50FA7B")).Bold(true)
	t.SetStyles(tStyle)

	// 4. Inicializa o Bubbles Viewport (Logs)
	vp := viewport.New(0, 0)

	return model{
		view:            viewMenu,
		list:            l,
		spinner:         s,
		statusTable:     t,
		logsViewport:    vp,
		isSetupComplete: setupDone,
	}
}

// Comandos assíncronos do Docker
func fetchStatusCmd() tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("docker", "compose", "ps", "--format", "{{.Service}}|{{.State}}|{{.Status}}|{{.Ports}}").CombinedOutput()
		if err != nil {
			return statusDataMsg{table.Row{"Erro", "Falha", string(out), "-"}}
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		var rows []table.Row
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			parts := strings.Split(line, "|")
			for len(parts) < 4 {
				parts = append(parts, "-")
			}
			rows = append(rows, table.Row{parts[0], parts[1], parts[2], parts[3]})
		}
		if len(rows) == 0 {
			rows = append(rows, table.Row{"-", "OFFLINE", "Nenhum container rodando", "-"})
		}
		return statusDataMsg(rows)
	}
}

func fetchLogsCmd() tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("docker", "compose", "logs", "--tail=150").CombinedOutput()
		if err != nil {
			return logsDataMsg("Erro ao buscar logs:\n" + string(out))
		}
		if strings.TrimSpace(string(out)) == "" {
			return logsDataMsg("Nenhum log gerado no momento.")
		}
		return logsDataMsg(string(out))
	}
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.winWidth = msg.Width
		m.winHeight = msg.Height
		m.list.SetSize(msg.Width-4, msg.Height-6)
		m.statusTable.SetWidth(msg.Width - 6)
		m.statusTable.SetHeight(msg.Height - 10)
		m.logsViewport.Width = msg.Width - 6
		m.logsViewport.Height = msg.Height - 10

	case spinner.TickMsg:
		if m.isLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case statusDataMsg:
		m.isLoading = false
		m.statusTable.SetRows(msg)

	case logsDataMsg:
		m.isLoading = false
		m.logsViewport.SetContent(string(msg))
		m.logsViewport.GotoBottom() // Abre nos logs mais recentes

	case tea.KeyMsg:
		switch m.view {
		case viewStatus:
			switch msg.String() {
			case "esc", "enter", "q", "Q", "b", "B":
				m.view = viewMenu
				return m, nil
			case "r", "R":
				m.isLoading = true
				m.loadingMsg = "Atualizando status dos containers..."
				return m, tea.Batch(m.spinner.Tick, fetchStatusCmd())
			}
			var cmd tea.Cmd
			m.statusTable, cmd = m.statusTable.Update(msg)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)

		case viewLogs:
			switch msg.String() {
			case "esc", "q", "Q", "b", "B":
				m.view = viewMenu
				return m, nil
			case "r", "R":
				m.isLoading = true
				m.loadingMsg = "Buscando novas linhas de logs..."
				return m, tea.Batch(m.spinner.Tick, fetchLogsCmd())
			}
			var cmd tea.Cmd
			m.logsViewport, cmd = m.logsViewport.Update(msg)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)

		case viewMenu:
			if m.list.FilterState() == list.Filtering {
				break
			}
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "enter":
				selected, ok := m.list.SelectedItem().(menuItem)
				if !ok {
					return m, nil
				}
				if selected.isExit {
					return m, tea.Quit
				}
				if selected.isStatus {
					m.view = viewStatus
					m.isLoading = true
					m.loadingMsg = "Consultando status no Docker..."
					return m, tea.Batch(m.spinner.Tick, fetchStatusCmd())
				}
				if selected.isLogs {
					m.view = viewLogs
					m.isLoading = true
					m.loadingMsg = "Carregando logs da stack..."
					return m, tea.Batch(m.spinner.Tick, fetchLogsCmd())
				}

				return m, runStrictlyWrappedCommand(selected.actionTitle, selected.cmd)
			}
		}
	}

	// Atualiza menu se o estado de setup mudou
	currentSetupState := isSetupDone()
	if currentSetupState != m.isSetupComplete {
		m.isSetupComplete = currentSetupState
		m.list.SetItems(getMenuItems(currentSetupState))
	}

	if m.view == viewMenu {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func runStrictlyWrappedCommand(title, rawCmd string) tea.Cmd {
	shellScript := fmt.Sprintf(`
		clear
		echo -e "\033[1;36m╔═════════════════════════════════════════════════════════════════════════╗\033[0m"
		echo -e "\033[1;36m║  %-70s ║\033[0m"
		echo -e "\033[1;36m╚═════════════════════════════════════════════════════════════════════════╝\033[0m\n"
		
		%s || true

		trap '' INT
		echo ""
		echo -e "\033[0;32m✔ Execução finalizada.\033[0m"
		echo ""
		read -r -p "👉 Pressione [ENTER] para voltar ao Runner..." </dev/tty
	`, title, rawCmd)

	c := exec.Command("bash", "-c", shellScript)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	return tea.ExecProcess(c, func(err error) tea.Msg {
		return nil
	})
}

func (m model) View() string {
	switch m.view {
	case viewStatus:
		return m.renderStatusView()
	case viewLogs:
		return m.renderLogsView()
	default:
		return m.renderMenuView()
	}
}

func (m model) renderMenuView() string {
	topBanner := ""
	if !m.isSetupComplete {
		topBanner = warningBox.Render("⚠️  PRIMEIRA EXECUÇÃO: O Setup inicial é obrigatório para descompactar e buildar.") + "\n"
	} else {
		topBanner = headerBox.Render("Ambiente: Ubuntu WSL • Docker Compose V2 • Pure CIP 7.7") + "\n"
	}

	return appStyle.Render(topBanner + m.list.View())
}

func (m model) renderStatusView() string {
	s := titleStyle.Render("📊 STATUS DOS CONTAINERS (DOCKER)") + "\n\n"

	if m.isLoading {
		s += fmt.Sprintf("%s %s\n\n", m.spinner.View(), m.loadingMsg)
	} else {
		s += m.statusTable.View() + "\n"
	}

	s += footerHelpStyle.Render("\nAtalhos: [↑/↓] Selecionar Linha  •  [R] 🔄 Atualizar  •  [Esc / Enter] ❮ Voltar ao Menu")
	return appStyle.Render(s)
}

func (m model) renderLogsView() string {
	s := titleStyle.Render("📜 LOGS DOS CONTAINERS (VIEWPORT)") + "\n\n"

	if m.isLoading {
		s += fmt.Sprintf("%s %s\n\n", m.spinner.View(), m.loadingMsg)
	} else {
		s += m.logsViewport.View() + "\n"
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B")).Render(
			fmt.Sprintf("\n[ Posicionamento: %3.f%% ]", m.logsViewport.ScrollPercent()*100),
		)
	}

	s += footerHelpStyle.Render("Atalhos: [↑/↓ ou Scroll] Rolar Linha  •  [PgUp/PgDn] Rolar Página  •  [R] 🔄 Atualizar  •  [Esc] ❮ Voltar")
	return appStyle.Render(s)
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Erro ao executar runner: %v\n", err)
		os.Exit(1)
	}
}