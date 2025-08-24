# 🎯 kubetui Navigable Resource Cards

## 🚀 **What's New - Interactive Resource Lists**

Instead of just showing counts, each card now displays **actual lists of resources** that you can navigate through!

### ✅ **Card Types & Contents**

| Card | Icon | Shows | Navigation |
|------|------|-------|------------|
| **[1] 🚢 Cluster** | Node names, status, versions | Press `1` |
| **[2] 📂 Namespaces** | Namespace names, status, age | Press `2` |
| **[3] 📦 Pods** | Pod names, status, namespace | Press `3` |
| **[4] 🌐 Services** | Service names, type, namespace | Press `4` |
| **[5] 🚀 Deployments** | Deploy names, ready status, namespace | Press `5` |
| **[6] 🖥️ Nodes** | Node names, ready status, version | Press `6` |

### ✅ **Two Navigation Modes**

#### **1. Card Navigation Mode (Default)**
- **Arrow Keys**: `↑/↓/←/→` to move between cards
- **Number Keys**: `1-6` to jump directly to any card
- **Enter**: Enter resource navigation mode for selected card

#### **2. Resource Navigation Mode** 
- **Enter** on a card or press **number key** to enter this mode
- **↑/↓**: Scroll through individual resources in the card
- **Enter**: Open detailed view of selected resource
- **Esc**: Return to card navigation mode

### ✅ **Visual Indicators**

**Card Selection:**
- **Blue border**: Selected card (card navigation mode)
- **Pink border + background**: Active card (resource navigation mode)

**Resource Selection:**
- **Highlighted row**: Selected resource within active card
- **Color-coded status**: 
  - 🟢 Green: Running/Ready/Active
  - 🟡 Yellow: Pending/NotReady  
  - 🔴 Red: Failed/Error

**Scrolling:**
- **(1/3)**: Page indicator when more resources than visible
- Shows up to 4 resources per card with automatic scrolling

## 🎮 **How to Use**

```bash
# Build and run
make build
./bin/kubetui dashboard
```

### **Navigation Flow:**

1. **Start**: Cards overview with blue border on selected card
2. **Select card**: Press `1-6` or use arrows + Enter
3. **Browse resources**: Card gets pink border, scroll with `↑/↓`
4. **Select resource**: Highlighted row shows selected resource  
5. **Open details**: Press Enter to go to full resource view
6. **Go back**: Press Esc to return to card selection

### **Example Card Content:**
```
[3] 📦 Pods
nginx-abc123      Running
mysql-def456      Pending  
redis-ghi789      Running
app-jkl012        Failed
(1/2)
```

## 🎯 **Key Features**

- **Live Data**: Real-time resource information
- **Smart Scrolling**: Automatic pagination for many resources  
- **Status Colors**: Visual status indicators
- **Quick Access**: Direct navigation with number keys
- **Resource Details**: Enter to view full resource information
- **Responsive**: Adapts to terminal size

This transforms the dashboard into a **fully interactive resource browser**! 🎉