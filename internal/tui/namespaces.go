package tui

import (
	"fmt"
	"strings"

	"kubetui/pkg/k8s"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

type namespacesModel struct {
	client     *k8s.Client
	namespaces []corev1.Namespace
	cursor     int
	loaded     bool
	err        error
	width      int
	height     int
}

type namespacesLoadedMsg struct {
	namespaces []corev1.Namespace
	err        error
}

func NewNamespacesModel(client *k8s.Client) namespacesModel {
	return namespacesModel{
		client: client,
		loaded: false,
	}
}

func (m namespacesModel) Init() tea.Cmd {
	return m.loadNamespaces
}

func (m namespacesModel) loadNamespaces() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	namespaces, err := rm.GetNamespaces()
	return namespacesLoadedMsg{namespaces: namespaces, err: err}
}

func (m namespacesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
		
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			return initialDashboardModel(m.client), nil
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.namespaces)-1 {
				m.cursor++
			}
		case "r":
			m.loaded = false
			return m, m.loadNamespaces
		case "enter", " ":
			if len(m.namespaces) > 0 {
				selectedNs := m.namespaces[m.cursor].Name
				return NewPodsModel(m.client, selectedNs), nil
			}
		}

	case namespacesLoadedMsg:
		m.namespaces = msg.namespaces
		m.err = msg.err
		m.loaded = true
	}

	return m, nil
}

func (m namespacesModel) View() string {
	s := titleStyle.Render("📂 Namespaces")
	s += "\n\n"

	if !m.loaded {
		s += renderEmptyState("Loading namespaces...", "Please wait while we fetch namespace information from your cluster")
	} else if m.err != nil {
		s += renderEmptyState(
			fmt.Sprintf("❌ Error loading namespaces: %v", m.err),
			"Check your kubeconfig and cluster connection")
	} else if len(m.namespaces) == 0 {
		s += renderEmptyState(
			"No namespaces found in this cluster",
			"Your cluster might be misconfigured or you may not have permissions")
	} else {
		header := fmt.Sprintf("%-30s %-15s %-15s\n", "NAME", "STATUS", "AGE")
		s += lipgloss.NewStyle().Bold(true).Render(header)
		s += strings.Repeat("-", 60) + "\n"

		for i, ns := range m.namespaces {
			age := getAge(ns.CreationTimestamp.Time)
			
			line := fmt.Sprintf("%-30s %-15s %-15s", 
				ns.Name, 
				string(ns.Status.Phase),
				age)

			if m.cursor == i {
				s += selectedStyle.Render(line) + "\n"
			} else {
				s += line + "\n"
			}
		}
	}

	width := m.width
	if width == 0 {
		width = 80
	}
	s += "\n" + renderHelpBar([]string{"↑/↓: navigate", "enter: view pods", "r: refresh", "esc: back", "q: quit"}, width)
	
	return s
}