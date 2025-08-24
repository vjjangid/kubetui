# kubetui

A cross-platform terminal-based UI for Kubernetes operations, similar to the Kubernetes dashboard but directly in your command line.

## Features

- 🚢 **Interactive Dashboard** - Navigate through Kubernetes resources with an intuitive TUI
- 📦 **Pod Management** - View and monitor pods across namespaces
- 🌐 **Service Discovery** - Browse services and their configurations
- 🚀 **Deployment Tracking** - Monitor deployment status and replicas
- 🖥️ **Node Overview** - Check cluster node status and information
- 📂 **Namespace Navigation** - Switch between namespaces seamlessly
- 🔄 **Real-time Refresh** - Update resource information on demand
- 🎨 **Beautiful UI** - Clean, colorful terminal interface using Bubble Tea

## Installation

### From Source
```bash
git clone https://github.com/YOUR_USERNAME/kubetui.git
cd kubetui
make build
sudo mv bin/kubetui /usr/local/bin/
```

### Using Go Install
```bash
go install github.com/YOUR_USERNAME/kubetui@latest
```

## Usage

### Launch Interactive Dashboard
```bash
kubetui dashboard
```

### View Specific Resources
```bash
# View pods in default namespace
kubetui pods

# View pods in specific namespace
kubetui pods -n kube-system
```

### Available Commands
- `kubetui dashboard` - Launch the interactive dashboard
- `kubetui pods` - View pods in a namespace
- `kubetui version` - Show version information

## Prerequisites

- Go 1.20+ (for building from source)
- Access to a Kubernetes cluster
- Valid kubeconfig file (typically at `~/.kube/config`)

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑/↓` or `k/j` | Navigate up/down |
| `Enter` or `Space` | Select item |
| `r` | Refresh current view |
| `Esc` | Go back to dashboard |
| `q` or `Ctrl+C` | Quit application |

## Configuration

kubetui uses your existing kubectl configuration. Make sure you have:

1. A valid kubeconfig file
2. Access to your Kubernetes cluster
3. Proper permissions to list resources

## Development

### Building
```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Clean build artifacts
make clean
```

### Running Tests
```bash
make test
```

### Code Formatting
```bash
make fmt
```

## Cross-Platform Support

kubetui supports the following platforms:
- Linux (amd64, arm64)
- macOS (amd64, arm64) 
- Windows (amd64, arm64)

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - For the amazing TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - For beautiful terminal styling
- [Cobra](https://github.com/spf13/cobra) - For the CLI framework
- [client-go](https://github.com/kubernetes/client-go) - For Kubernetes API interaction