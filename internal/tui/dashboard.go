package tui

import (
	"fmt"

	"kubetui/pkg/k8s"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Align(lipgloss.Center)

	menuStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(2, 4).
			Align(lipgloss.Center)

	selectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Bold(true).
			Padding(0, 2)

	dashboardContainerStyle = lipgloss.NewStyle().
			Padding(2, 0)
)

type dashboardResource struct {
	name   string
	status string
	info   string
}

type dashboardCard struct {
	number      int
	title       string
	icon        string
	resources   []dashboardResource
	status      string
	cursor      int
	offset      int
}

type dashboardModel struct {
	client           *k8s.Client
	cards            []dashboardCard
	selectedCard     int
	connectionErr    error
	tested           bool
	width            int
	height           int
	loading          map[int]bool
	navigateMode     bool   // true when navigating within a card
	selectedNamespace string // currently selected namespace for filtering
}

func initialDashboardModel(client *k8s.Client) dashboardModel {
	return dashboardModel{
		client: client,
		cards: []dashboardCard{
			{number: 1, title: "Cluster", icon: "🚢", resources: []dashboardResource{}, status: "loading"},
			{number: 2, title: "Namespaces", icon: "📂", resources: []dashboardResource{}, status: "loading"},
			{number: 3, title: "Pods", icon: "📦", resources: []dashboardResource{}, status: "loading"},
			{number: 4, title: "Services", icon: "🌐", resources: []dashboardResource{}, status: "loading"},
			{number: 5, title: "Deployments", icon: "🚀", resources: []dashboardResource{}, status: "loading"},
			{number: 6, title: "Nodes", icon: "🖥️", resources: []dashboardResource{}, status: "loading"},
		},
		loading:           make(map[int]bool),
		tested:            false,
		selectedCard:      0,
		navigateMode:      false,
		selectedNamespace: "", // empty means show all namespaces
	}
}

type connectionTestMsg struct {
	err error
}

type dashboardDataMsg struct {
	cardType  string
	resources []dashboardResource
	status    string
	err       error
}

type namespaceSelectedMsg struct {
	namespace string
}

func (m dashboardModel) Init() tea.Cmd {
	return tea.Batch(
		m.testConnection,
		m.loadClusterInfo,
		m.loadNamespaces,
		m.loadPods,
		m.loadServices,
		m.loadDeployments,
		m.loadNodes,
	)
}

func (m dashboardModel) testConnection() tea.Msg {
	err := m.client.TestConnection()
	return connectionTestMsg{err: err}
}

func (m dashboardModel) loadClusterInfo() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	nodes, err := rm.GetNodes()
	if err != nil {
		return dashboardDataMsg{cardType: "cluster", resources: []dashboardResource{}, status: "error", err: err}
	}
	
	resources := []dashboardResource{}
	for _, node := range nodes {
		status := "Unknown"
		for _, condition := range node.Status.Conditions {
			if condition.Type == "Ready" {
				if condition.Status == "True" {
					status = "Ready"
				} else {
					status = "NotReady"
				}
				break
			}
		}
		resources = append(resources, dashboardResource{
			name:   node.Name,
			status: status,
			info:   node.Status.NodeInfo.KubeletVersion,
		})
	}
	
	return dashboardDataMsg{cardType: "cluster", resources: resources, status: "ready"}
}

func (m dashboardModel) loadNamespaces() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	namespaces, err := rm.GetNamespaces()
	if err != nil {
		return dashboardDataMsg{cardType: "namespaces", resources: []dashboardResource{}, status: "error", err: err}
	}
	
	resources := []dashboardResource{}
	for _, ns := range namespaces {
		resources = append(resources, dashboardResource{
			name:   ns.Name,
			status: string(ns.Status.Phase),
			info:   getAge(ns.CreationTimestamp.Time),
		})
	}
	
	return dashboardDataMsg{cardType: "namespaces", resources: resources, status: "ready"}
}

func (m dashboardModel) loadPods() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	
	var pods []corev1.Pod
	var err error
	
	if m.selectedNamespace == "" {
		pods, err = rm.GetAllPods()
	} else {
		pods, err = rm.GetPods(m.selectedNamespace)
	}
	
	if err != nil {
		return dashboardDataMsg{cardType: "pods", resources: []dashboardResource{}, status: "error", err: err}
	}
	
	resources := []dashboardResource{}
	for _, pod := range pods {
		info := pod.Namespace
		if m.selectedNamespace != "" {
			// Show age instead of namespace when filtered by namespace
			info = getAge(pod.CreationTimestamp.Time)
		}
		resources = append(resources, dashboardResource{
			name:   pod.Name,
			status: string(pod.Status.Phase),
			info:   info,
		})
	}
	
	return dashboardDataMsg{cardType: "pods", resources: resources, status: "ready"}
}

func (m dashboardModel) loadServices() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	
	var services []corev1.Service
	var err error
	
	if m.selectedNamespace == "" {
		services, err = rm.GetAllServices()
	} else {
		services, err = rm.GetServices(m.selectedNamespace)
	}
	
	if err != nil {
		return dashboardDataMsg{cardType: "services", resources: []dashboardResource{}, status: "error", err: err}
	}
	
	resources := []dashboardResource{}
	for _, svc := range services {
		info := svc.Namespace
		if m.selectedNamespace != "" {
			// Show service type and port info when filtered by namespace
			ports := ""
			if len(svc.Spec.Ports) > 0 {
				ports = fmt.Sprintf(":%d", svc.Spec.Ports[0].Port)
			}
			info = string(svc.Spec.Type) + ports
		}
		resources = append(resources, dashboardResource{
			name:   svc.Name,
			status: string(svc.Spec.Type),
			info:   info,
		})
	}
	
	return dashboardDataMsg{cardType: "services", resources: resources, status: "ready"}
}

func (m dashboardModel) loadDeployments() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	
	var deployments []appsv1.Deployment
	var err error
	
	if m.selectedNamespace == "" {
		deployments, err = rm.GetAllDeployments()
	} else {
		deployments, err = rm.GetDeployments(m.selectedNamespace)
	}
	
	if err != nil {
		return dashboardDataMsg{cardType: "deployments", resources: []dashboardResource{}, status: "error", err: err}
	}
	
	resources := []dashboardResource{}
	for _, deploy := range deployments {
		ready := fmt.Sprintf("%d/%d", deploy.Status.ReadyReplicas, deploy.Status.Replicas)
		info := deploy.Namespace
		if m.selectedNamespace != "" {
			// Show age instead of namespace when filtered by namespace
			info = getAge(deploy.CreationTimestamp.Time)
		}
		resources = append(resources, dashboardResource{
			name:   deploy.Name,
			status: ready,
			info:   info,
		})
	}
	
	return dashboardDataMsg{cardType: "deployments", resources: resources, status: "ready"}
}

func (m dashboardModel) loadNodes() tea.Msg {
	rm := k8s.NewResourceManager(m.client)
	nodes, err := rm.GetNodes()
	if err != nil {
		return dashboardDataMsg{cardType: "nodes", resources: []dashboardResource{}, status: "error", err: err}
	}
	
	resources := []dashboardResource{}
	for _, node := range nodes {
		status := "Unknown"
		for _, condition := range node.Status.Conditions {
			if condition.Type == "Ready" {
				if condition.Status == "True" {
					status = "Ready"
				} else {
					status = "NotReady"
				}
				break
			}
		}
		resources = append(resources, dashboardResource{
			name:   node.Name,
			status: status,
			info:   node.Status.NodeInfo.KubeletVersion,
		})
	}
	
	return dashboardDataMsg{cardType: "nodes", resources: resources, status: "ready"}
}

func (m dashboardModel) reloadNamespaceData() tea.Cmd {
	return tea.Batch(
		m.loadPods,
		m.loadServices,
		m.loadDeployments,
	)
}

func (m dashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
		
	case connectionTestMsg:
		m.connectionErr = msg.err
		m.tested = true
		return m, nil
		
	case dashboardDataMsg:
		// Update the corresponding card
		for i := range m.cards {
			switch msg.cardType {
			case "cluster":
				if m.cards[i].title == "Cluster" {
					m.cards[i].resources = msg.resources
					m.cards[i].status = msg.status
				}
			case "namespaces":
				if m.cards[i].title == "Namespaces" {
					m.cards[i].resources = msg.resources
					m.cards[i].status = msg.status
				}
			case "pods":
				if m.cards[i].title == "Pods" {
					m.cards[i].resources = msg.resources
					m.cards[i].status = msg.status
				}
			case "services":
				if m.cards[i].title == "Services" {
					m.cards[i].resources = msg.resources
					m.cards[i].status = msg.status
				}
			case "deployments":
				if m.cards[i].title == "Deployments" {
					m.cards[i].resources = msg.resources
					m.cards[i].status = msg.status
				}
			case "nodes":
				if m.cards[i].title == "Nodes" {
					m.cards[i].resources = msg.resources
					m.cards[i].status = msg.status
				}
			}
		}
		return m, nil
		
	case namespaceSelectedMsg:
		m.selectedNamespace = msg.namespace
		// Mark affected cards as loading and reload their data
		for i := range m.cards {
			switch m.cards[i].title {
			case "Pods", "Services", "Deployments":
				m.cards[i].status = "loading"
				m.cards[i].resources = []dashboardResource{}
				m.cards[i].cursor = 0
				m.cards[i].offset = 0
			}
		}
		return m, m.reloadNamespaceData()
		
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "1", "2", "3", "4", "5", "6":
			cardNum := int(msg.String()[0]) - '1'
			if cardNum >= 0 && cardNum < len(m.cards) {
				m.selectedCard = cardNum
				m.navigateMode = true
			}
			return m, nil

		case "esc":
			m.navigateMode = false
			return m, nil

		case "up", "k":
			if m.navigateMode {
				// Navigate within the selected card
				if m.cards[m.selectedCard].cursor > 0 {
					m.cards[m.selectedCard].cursor--
					// Adjust offset for scrolling
					if m.cards[m.selectedCard].cursor < m.cards[m.selectedCard].offset {
						m.cards[m.selectedCard].offset = m.cards[m.selectedCard].cursor
					}
				}
			} else {
				// Navigate between cards
				if m.selectedCard >= 3 {
					m.selectedCard -= 3
				}
			}

		case "down", "j":
			if m.navigateMode {
				// Navigate within the selected card
				if m.cards[m.selectedCard].cursor < len(m.cards[m.selectedCard].resources)-1 {
					m.cards[m.selectedCard].cursor++
					// Adjust offset for scrolling (dynamic max visible based on terminal size)
					maxVisible := m.getMaxVisibleResources()
					if m.cards[m.selectedCard].cursor >= m.cards[m.selectedCard].offset+maxVisible {
						m.cards[m.selectedCard].offset = m.cards[m.selectedCard].cursor - maxVisible + 1
					}
				}
			} else {
				// Navigate between cards
				if m.selectedCard < 3 {
					m.selectedCard += 3
				}
			}

		case "left", "h":
			if !m.navigateMode {
				if m.selectedCard%3 > 0 {
					m.selectedCard--
				}
			}

		case "right", "l":
			if !m.navigateMode {
				if m.selectedCard%3 < 2 && m.selectedCard < len(m.cards)-1 {
					m.selectedCard++
				}
			}

		case "enter", " ":
			if m.navigateMode {
				// Handle resource selection
				switch m.selectedCard {
				case 1: // Namespaces - select namespace for filtering
					if len(m.cards[1].resources) > 0 {
						selectedNs := m.cards[1].resources[m.cards[1].cursor].name
						m.navigateMode = false
						return m, func() tea.Msg {
							return namespaceSelectedMsg{namespace: selectedNs}
						}
					}
				case 2: // Pods
					return NewPodsModel(m.client, m.getEffectiveNamespace()), nil
				case 3: // Services
					return NewServicesModel(m.client, m.getEffectiveNamespace()), nil
				case 4: // Deployments
					return NewDeploymentsModel(m.client, m.getEffectiveNamespace()), nil
				case 5: // Nodes
					return NewNodesModel(m.client), nil
				}
			} else {
				// Enter navigation mode for selected card
				m.navigateMode = true
			}
			
		case "r":
			if m.navigateMode && m.selectedCard == 1 {
				// Clear namespace filter when pressing 'r' on namespaces card
				m.navigateMode = false
				return m, func() tea.Msg {
					return namespaceSelectedMsg{namespace: ""}
				}
			}
		}
	}

	return m, nil
}

func (m dashboardModel) getEffectiveNamespace() string {
	if m.selectedNamespace == "" {
		return "default"
	}
	return m.selectedNamespace
}

func (m dashboardModel) getMaxVisibleResources() int {
	// Calculate max visible resources based on terminal height
	height := m.height
	if height == 0 {
		height = 30
	}
	
	if height < 20 {
		return 3
	} else if height >= 35 {
		return 5
	} else {
		return 4
	}
}

func (m dashboardModel) View() string {
	// Get current terminal dimensions
	width := m.width
	height := m.height
	
	// Set fallback dimensions if not available
	if width == 0 {
		width = 120
	}
	if height == 0 {
		height = 30
	}

	// Handle very small terminals
	minHeight := 15
	if height < minHeight {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true).
			Render(fmt.Sprintf("Terminal too small (height: %d)\nMinimum required: %d rows\nPlease resize your terminal", height, minHeight))
	}

	// Calculate responsive content area
	titleHeight := 1
	helpBarHeight := 1
	paddingHeight := 4 // Top and bottom padding
	
	contentHeight := height - titleHeight - helpBarHeight - paddingHeight
	if contentHeight < 10 {
		contentHeight = 10
	}

	// Create responsive title with truncation for small widths
	titleText := "🚢 kubetui Dashboard"
	if m.selectedNamespace != "" {
		nsText := fmt.Sprintf(" | Namespace: %s", m.selectedNamespace)
		if len(titleText+nsText) > width-4 {
			// Truncate namespace name if too long
			maxNsLen := width - len(titleText) - 15 // Leave space for " | Namespace: ..."
			if maxNsLen > 0 && len(m.selectedNamespace) > maxNsLen {
				nsText = fmt.Sprintf(" | Namespace: %s...", m.selectedNamespace[:maxNsLen-3])
			}
		}
		titleText += nsText
	}
	title := titleStyle.Width(width).Render(titleText)

	var content string

	if !m.tested {
		content = renderEmptyState("Testing cluster connection...", "Please wait while we verify your Kubernetes cluster connection")
	} else if m.connectionErr != nil {
		content = renderEmptyState(
			fmt.Sprintf("❌ Failed to connect to Kubernetes cluster: %v", m.connectionErr),
			"Check your kubeconfig file and cluster connection")
	} else {
		// Render cards with current width
		content = m.renderCards(width)
	}

	// Create responsive main content container
	mainContentStyle := lipgloss.NewStyle().
		Width(width).
		MaxHeight(contentHeight).
		Padding(1, 0)
	
	mainContent := mainContentStyle.Render(title + "\n\n" + content)

	// Create context-aware help bar with responsive text
	helpTexts := m.getHelpTexts(width)
	helpBar := renderHelpBar(helpTexts, width)

	// Combine everything
	return lipgloss.JoinVertical(lipgloss.Left, mainContent, helpBar)
}

func (m dashboardModel) getHelpTexts(width int) []string {
	// Responsive help text based on terminal width
	if width < 100 {
		// Short help for narrow terminals
		if m.navigateMode {
			return []string{"↑/↓: scroll", "enter: select", "esc: back", "q: quit"}
		} else {
			return []string{"1-6: cards", "arrows: nav", "enter: open", "q: quit"}
		}
	}
	
	// Full help text for normal terminals
	if m.navigateMode {
		if m.selectedCard == 1 { // Namespaces card
			return []string{"↑/↓: scroll namespaces", "enter: filter by namespace", "r: clear filter", "esc: back", "q: quit"}
		} else {
			return []string{"↑/↓: scroll resources", "enter: open detail", "esc: back to cards", "q: quit"}
		}
	} else {
		if m.selectedNamespace != "" {
			return []string{"1-6: select card", "↑/↓/←/→: navigate", "enter: browse", fmt.Sprintf("ns: %s", m.selectedNamespace), "q: quit"}
		} else {
			return []string{"1-6: select card", "↑/↓/←/→: navigate", "enter: browse resources", "q: quit"}
		}
	}
}

func (m dashboardModel) renderCards(width int) string {
	// Handle small terminal sizes gracefully
	minWidth := 90 // Minimum terminal width for proper layout
	if width < minWidth {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true).
			Render(fmt.Sprintf("Terminal too small (width: %d)\nMinimum required: %d columns\nPlease resize your terminal", width, minWidth))
	}

	// Calculate responsive dimensions
	// Leave margins for borders, padding, and spacing
	totalPadding := 8  // Main content padding
	totalSpacing := 4  // Space between cards
	totalBorders := 6  // Border characters (2 per card * 3 cards)
	
	availableWidth := width - totalPadding - totalSpacing - totalBorders
	cardWidth := availableWidth / 3
	
	// Ensure minimum and maximum card widths
	minCardWidth := 22
	maxCardWidth := 45
	
	if cardWidth < minCardWidth {
		cardWidth = minCardWidth
	} else if cardWidth > maxCardWidth {
		cardWidth = maxCardWidth
	}
	
	// Responsive card height based on terminal size
	cardHeight := 9
	if width >= 140 {
		cardHeight = 11
	} else if width < 100 {
		cardHeight = 8
	}

	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Width(cardWidth).
		Height(cardHeight).
		Padding(0, 1).
		MarginRight(1)

	selectedCardStyle := cardStyle.Copy().
		BorderForeground(lipgloss.Color("62"))

	navigateCardStyle := cardStyle.Copy().
		BorderForeground(lipgloss.Color("205")).
		Background(lipgloss.Color("235"))

	// Top row (cards 0, 1, 2)
	var topRowCards []string
	for i := 0; i < 3 && i < len(m.cards); i++ {
		card := m.cards[i]
		style := cardStyle
		
		if m.selectedCard == i {
			if m.navigateMode {
				style = navigateCardStyle
			} else {
				style = selectedCardStyle
			}
		}

		cardContent := m.renderCardContent(card, i, cardHeight)
		topRowCards = append(topRowCards, style.Render(cardContent))
	}
	
	// Bottom row (cards 3, 4, 5)  
	var bottomRowCards []string
	for i := 3; i < 6 && i < len(m.cards); i++ {
		card := m.cards[i]
		style := cardStyle
		
		if m.selectedCard == i {
			if m.navigateMode {
				style = navigateCardStyle
			} else {
				style = selectedCardStyle
			}
		}

		cardContent := m.renderCardContent(card, i, cardHeight)
		bottomRowCards = append(bottomRowCards, style.Render(cardContent))
	}

	// Join cards horizontally for each row
	var rows []string
	if len(topRowCards) > 0 {
		topRow := lipgloss.JoinHorizontal(lipgloss.Top, topRowCards...)
		rows = append(rows, topRow)
	}
	
	if len(bottomRowCards) > 0 {
		bottomRow := lipgloss.JoinHorizontal(lipgloss.Top, bottomRowCards...)
		rows = append(rows, bottomRow)
	}

	// Join rows vertically with spacing
	if len(rows) > 1 {
		return lipgloss.JoinVertical(lipgloss.Left, rows[0], "\n", rows[1])
	} else if len(rows) == 1 {
		return rows[0]
	}
	
	return ""
}

func (m dashboardModel) renderCardContent(card dashboardCard, cardIndex int, cardHeight int) string {
	numberStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Bold(true)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("230"))

	resourceStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	selectedResourceStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("230")).
		Background(lipgloss.Color("62")).
		Bold(true)

	statusRunningStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
	statusErrorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	statusPendingStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("214"))

	// Create header line with number, icon, and title
	headerLine := fmt.Sprintf("%s %s %s",
		numberStyle.Render(fmt.Sprintf("[%d]", card.number)),
		card.icon,
		titleStyle.Render(card.title))

	content := headerLine + "\n"

	if card.status == "loading" {
		content += lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("Loading...")
	} else if card.status == "error" {
		content += lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("Error loading")
	} else if len(card.resources) == 0 {
		content += lipgloss.NewStyle().Foreground(lipgloss.Color("243")).Render("No resources")
	} else {
		// Responsive resource display based on card height
		maxVisible := 4
		if cardHeight <= 8 {
			maxVisible = 3
		} else if cardHeight >= 11 {
			maxVisible = 5
		}
		
		start := card.offset
		end := start + maxVisible
		if end > len(card.resources) {
			end = len(card.resources)
		}

		for i := start; i < end; i++ {
			resource := card.resources[i]
			
			// Truncate long names
			name := resource.name
			if len(name) > 18 {
				name = name[:15] + "..."
			}

			// Apply status coloring
			var statusText string
			switch resource.status {
			case "Running", "Ready", "Active":
				statusText = statusRunningStyle.Render(resource.status)
			case "Pending", "NotReady":
				statusText = statusPendingStyle.Render(resource.status)
			case "Failed", "Error":
				statusText = statusErrorStyle.Render(resource.status)
			default:
				statusText = resource.status
			}

			line := fmt.Sprintf("%-15s %s", name, statusText)
			
			// Special handling for namespaces card - highlight selected namespace
			if cardIndex == 1 && card.title == "Namespaces" && m.selectedNamespace != "" && resource.name == m.selectedNamespace {
				// Highlight selected namespace with special style
				selectedNsStyle := lipgloss.NewStyle().
					Foreground(lipgloss.Color("205")).
					Background(lipgloss.Color("235")).
					Bold(true)
				line = selectedNsStyle.Render("▶ " + line)
			} else if m.navigateMode && cardIndex == m.selectedCard && i == card.cursor {
				line = selectedResourceStyle.Render(line)
			} else {
				line = resourceStyle.Render(line)
			}
			
			content += line + "\n"
		}

		// Show scroll indicator if needed
		if len(card.resources) > maxVisible {
			totalPages := (len(card.resources) + maxVisible - 1) / maxVisible
			currentPage := (card.offset / maxVisible) + 1
			scrollInfo := fmt.Sprintf("(%d/%d)", currentPage, totalPages)
			content += lipgloss.NewStyle().Foreground(lipgloss.Color("243")).Render(scrollInfo)
		}
	}

	return content
}

func RunDashboard(client *k8s.Client) error {
	p := tea.NewProgram(initialDashboardModel(client), tea.WithAltScreen())
	_, err := p.Run()
	return err
}