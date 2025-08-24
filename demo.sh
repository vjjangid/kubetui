#!/bin/bash

# Demo script for kubetui
echo "🚢 kubetui Demo - Testing Different Scenarios"
echo "============================================="

echo ""
echo "1. Building kubetui..."
make build

echo ""
echo "2. Testing basic functionality..."
echo "   Version check:"
./bin/kubetui version

echo ""
echo "3. Testing help system:"
./bin/kubetui --help

echo ""
echo "4. Testing pods command help:"
./bin/kubetui pods --help

echo ""
echo "✅ Basic tests completed!"
echo ""
echo "To test the interactive UI:"
echo "  ./bin/kubetui dashboard    # Launch main dashboard"
echo "  ./bin/kubetui pods         # View pods directly"
echo "  ./bin/kubetui pods -n kube-system  # View pods in specific namespace"
echo ""
echo "🎮 Keyboard shortcuts in the UI:"
echo "  ↑/↓ or k/j  - Navigate"
echo "  Enter/Space - Select"
echo "  r           - Refresh"
echo "  Esc         - Back to dashboard"
echo "  q           - Quit"
echo ""
echo "💡 The tool now shows helpful messages when:"
echo "   - No resources are found"
echo "   - Cluster connection fails"
echo "   - Loading is in progress"
echo "   - And provides a persistent help bar at the bottom!"