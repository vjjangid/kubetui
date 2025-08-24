package tui

import (
	"fmt"
	"strings"

	"kubetui/pkg/k8s"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

type nodesModel struct {
	client *k8s.Client
	nodes  []corev1.Node
	cursor int
	loaded bool
	err    error
	width  int
	height int
}

type nodesLoadedMsg struct {
	nodes []corev1.Node
	err   error
}

func NewNodesModel(client *k8s.Client) nodesModel {
	return nodesModel{
		client: client,
		loaded: false,
	}
}

func (m nodesModel) Init() tea.Cmd {
	return m.loadNodes
}

func (m nodesModel) loadNodes() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	nodes, err := rm.GetNodes()
	return nodesLoadedMsg{nodes: nodes, err: err}
}

func (m nodesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if m.cursor < len(m.nodes)-1 {
				m.cursor++
			}
		case "r":
			m.loaded = false
			return m, m.loadNodes
		}

	case nodesLoadedMsg:
		m.nodes = msg.nodes
		m.err = msg.err
		m.loaded = true
	}

	return m, nil
}

func (m nodesModel) View() string {
	s := titleStyle.Render("🖥️  Cluster Nodes")
	s += "\n\n"

	if !m.loaded {
		s += renderEmptyState("Loading nodes...", "Please wait while we fetch node information from your cluster")
	} else if m.err != nil {
		s += renderEmptyState(
			fmt.Sprintf("❌ Error loading nodes: %v", m.err),
			"Check your kubeconfig and cluster connection")
	} else if len(m.nodes) == 0 {
		s += renderEmptyState(
			"No nodes found in this cluster",
			"Your cluster might be empty or you may not have permissions to view nodes")
	} else {
		header := fmt.Sprintf("%-30s %-10s %-15s %-10s %-15s\n", "NAME", "STATUS", "ROLES", "VERSION", "AGE")
		s += lipgloss.NewStyle().Bold(true).Render(header)
		s += strings.Repeat("-", 80) + "\n"

		for i, node := range m.nodes {
			status := getNodeStatus(node)
			roles := getNodeRoles(node)
			version := node.Status.NodeInfo.KubeletVersion
			age := getAge(node.CreationTimestamp.Time)
			
			line := fmt.Sprintf("%-30s %-10s %-15s %-10s %-15s", 
				node.Name, 
				status,
				roles,
				version,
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

func getNodeStatus(node corev1.Node) string {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			if condition.Status == corev1.ConditionTrue {
				return "Ready"
			}
			return "NotReady"
		}
	}
	return "Unknown"
}

func getNodeRoles(node corev1.Node) string {
	roles := []string{}
	
	for label := range node.Labels {
		if strings.HasPrefix(label, "node-role.kubernetes.io/") {
			role := strings.TrimPrefix(label, "node-role.kubernetes.io/")
			if role == "" {
				role = "master"
			}
			roles = append(roles, role)
		}
	}
	
	if len(roles) == 0 {
		return "<none>"
	}
	
	result := strings.Join(roles, ",")
	if len(result) > 15 {
		return result[:12] + "..."
	}
	return result
}