package tui

import (
	"fmt"
	"strings"

	"kubetui/pkg/k8s"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

type servicesModel struct {
	client    *k8s.Client
	namespace string
	services  []corev1.Service
	cursor    int
	loaded    bool
	err       error
	width     int
	height    int
}

type servicesLoadedMsg struct {
	services []corev1.Service
	err      error
}

func NewServicesModel(client *k8s.Client, namespace string) servicesModel {
	return servicesModel{
		client:    client,
		namespace: namespace,
		loaded:    false,
	}
}

func (m servicesModel) Init() tea.Cmd {
	return m.loadServices
}

func (m servicesModel) loadServices() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	services, err := rm.GetServices(m.namespace)
	return servicesLoadedMsg{services: services, err: err}
}

func (m servicesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if m.cursor < len(m.services)-1 {
				m.cursor++
			}
		case "r":
			m.loaded = false
			return m, m.loadServices
		}

	case servicesLoadedMsg:
		m.services = msg.services
		m.err = msg.err
		m.loaded = true
	}

	return m, nil
}

func (m servicesModel) View() string {
	s := titleStyle.Render(fmt.Sprintf("🌐 Services in namespace: %s", m.namespace))
	s += "\n\n"

	if !m.loaded {
		s += renderEmptyState("Loading services...", "Please wait while we fetch service information from your cluster")
	} else if m.err != nil {
		s += renderEmptyState(
			fmt.Sprintf("❌ Error loading services: %v", m.err),
			"Check your kubeconfig and cluster connection")
	} else if len(m.services) == 0 {
		s += renderEmptyState(
			"No services found in this namespace",
			"Try creating some services or switch to a different namespace")
	} else {
		header := fmt.Sprintf("%-30s %-15s %-20s %-15s\n", "NAME", "TYPE", "CLUSTER-IP", "PORTS")
		s += lipgloss.NewStyle().Bold(true).Render(header)
		s += strings.Repeat("-", 80) + "\n"

		for i, svc := range m.services {
			ports := formatPorts(svc.Spec.Ports)
			
			line := fmt.Sprintf("%-30s %-15s %-20s %-15s", 
				svc.Name, 
				string(svc.Spec.Type),
				svc.Spec.ClusterIP,
				ports)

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

func formatPorts(ports []corev1.ServicePort) string {
	if len(ports) == 0 {
		return "None"
	}
	
	var portStrs []string
	for _, port := range ports {
		if port.NodePort != 0 {
			portStrs = append(portStrs, fmt.Sprintf("%d:%d/%s", port.Port, port.NodePort, port.Protocol))
		} else {
			portStrs = append(portStrs, fmt.Sprintf("%d/%s", port.Port, port.Protocol))
		}
	}
	
	result := strings.Join(portStrs, ",")
	if len(result) > 15 {
		return result[:12] + "..."
	}
	return result
}