package tui

import (
	"fmt"
	"strings"

	"kubetui/pkg/k8s"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

type podsModel struct {
	client    *k8s.Client
	namespace string
	pods      []corev1.Pod
	cursor    int
	loaded    bool
	err       error
	width     int
	height    int
}

type podsLoadedMsg struct {
	pods []corev1.Pod
	err  error
}

func NewPodsModel(client *k8s.Client, namespace string) podsModel {
	return podsModel{
		client:    client,
		namespace: namespace,
		loaded:    false,
	}
}

func (m podsModel) Init() tea.Cmd {
	return m.loadPods
}

func (m podsModel) loadPods() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	pods, err := rm.GetPods(m.namespace)
	return podsLoadedMsg{pods: pods, err: err}
}

func (m podsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if m.cursor < len(m.pods)-1 {
				m.cursor++
			}
		case "r":
			m.loaded = false
			return m, m.loadPods
		}

	case podsLoadedMsg:
		m.pods = msg.pods
		m.err = msg.err
		m.loaded = true
	}

	return m, nil
}

func (m podsModel) View() string {
	width := m.width
	height := m.height
	if width == 0 {
		width = 80
	}
	if height == 0 {
		height = 24
	}

	// Calculate content area (leave space for help bar)
	contentHeight := height - 3

	title := titleStyle.Width(width).Render(fmt.Sprintf("📦 Pods in namespace: %s", m.namespace))
	
	var content string
	if !m.loaded {
		content = renderEmptyState("Loading pods...", "Please wait while we fetch pod information from your cluster")
	} else if m.err != nil {
		content = renderEmptyState(
			fmt.Sprintf("❌ Error loading pods: %v", m.err),
			"Check your kubeconfig and cluster connection")
	} else if len(m.pods) == 0 {
		content = renderEmptyState(
			"No pods found in this namespace",
			"Try deploying some pods or switch to a different namespace")
	} else {
		header := fmt.Sprintf("%-30s %-15s %-10s %-15s\n", "NAME", "STATUS", "READY", "AGE")
		content = lipgloss.NewStyle().Bold(true).Render(header)
		content += strings.Repeat("-", 70) + "\n"

		for i, pod := range m.pods {
			ready := fmt.Sprintf("%d/%d", 
				getReadyContainers(pod.Status.ContainerStatuses),
				len(pod.Spec.Containers))
			
			age := getAge(pod.CreationTimestamp.Time)
			
			line := fmt.Sprintf("%-30s %-15s %-10s %-15s", 
				pod.Name, 
				string(pod.Status.Phase),
				ready,
				age)

			if m.cursor == i {
				content += selectedStyle.Render(line) + "\n"
			} else {
				content += line + "\n"
			}
		}
	}

	// Create the main content area
	mainContent := lipgloss.NewStyle().
		Width(width).
		Height(contentHeight).
		Padding(1, 0).
		Render(title + "\n\n" + content)

	// Create help bar
	helpBar := renderHelpBar([]string{"↑/↓: navigate", "r: refresh", "esc: back", "q: quit"}, width)

	// Combine everything
	return lipgloss.JoinVertical(lipgloss.Left, mainContent, helpBar)
}

func getReadyContainers(statuses []corev1.ContainerStatus) int {
	ready := 0
	for _, status := range statuses {
		if status.Ready {
			ready++
		}
	}
	return ready
}

func RunPodsView(client *k8s.Client, namespace string) error {
	p := tea.NewProgram(NewPodsModel(client, namespace), tea.WithAltScreen())
	_, err := p.Run()
	return err
}