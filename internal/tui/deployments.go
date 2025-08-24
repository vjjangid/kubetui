package tui

import (
	"fmt"
	"strings"

	"kubetui/pkg/k8s"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	appsv1 "k8s.io/api/apps/v1"
)

type deploymentsModel struct {
	client      *k8s.Client
	namespace   string
	deployments []appsv1.Deployment
	cursor      int
	loaded      bool
	err         error
	width       int
	height      int
}

type deploymentsLoadedMsg struct {
	deployments []appsv1.Deployment
	err         error
}

func NewDeploymentsModel(client *k8s.Client, namespace string) deploymentsModel {
	return deploymentsModel{
		client:    client,
		namespace: namespace,
		loaded:    false,
	}
}

func (m deploymentsModel) Init() tea.Cmd {
	return m.loadDeployments
}

func (m deploymentsModel) loadDeployments() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	deployments, err := rm.GetDeployments(m.namespace)
	return deploymentsLoadedMsg{deployments: deployments, err: err}
}

func (m deploymentsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if m.cursor < len(m.deployments)-1 {
				m.cursor++
			}
		case "r":
			m.loaded = false
			return m, m.loadDeployments
		}

	case deploymentsLoadedMsg:
		m.deployments = msg.deployments
		m.err = msg.err
		m.loaded = true
	}

	return m, nil
}

func (m deploymentsModel) View() string {
	s := titleStyle.Render(fmt.Sprintf("🚀 Deployments in namespace: %s", m.namespace))
	s += "\n\n"

	if !m.loaded {
		s += renderEmptyState("Loading deployments...", "Please wait while we fetch deployment information from your cluster")
	} else if m.err != nil {
		s += renderEmptyState(
			fmt.Sprintf("❌ Error loading deployments: %v", m.err),
			"Check your kubeconfig and cluster connection")
	} else if len(m.deployments) == 0 {
		s += renderEmptyState(
			"No deployments found in this namespace",
			"Try creating some deployments or switch to a different namespace")
	} else {
		header := fmt.Sprintf("%-30s %-10s %-10s %-10s %-15s\n", "NAME", "READY", "UP-TO-DATE", "AVAILABLE", "AGE")
		s += lipgloss.NewStyle().Bold(true).Render(header)
		s += strings.Repeat("-", 75) + "\n"

		for i, deployment := range m.deployments {
			ready := fmt.Sprintf("%d/%d", deployment.Status.ReadyReplicas, deployment.Status.Replicas)
			upToDate := fmt.Sprintf("%d", deployment.Status.UpdatedReplicas)
			available := fmt.Sprintf("%d", deployment.Status.AvailableReplicas)
			age := getAge(deployment.CreationTimestamp.Time)
			
			line := fmt.Sprintf("%-30s %-10s %-10s %-10s %-15s", 
				deployment.Name, 
				ready,
				upToDate,
				available,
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
	s += "\n" + renderHelpBar([]string{"↑/↓: navigate", "r: refresh", "esc: back", "q: quit"}, width)
	
	return s
}