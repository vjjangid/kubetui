# 🎯 kubetui Namespace-Aware Dashboard

## 🚀 **What's New - Namespace Filtering**

The dashboard is now **namespace-aware**! You can select a namespace and all resource cards will filter to show only resources from that namespace.

## ✅ **How Namespace Filtering Works**

### **Default State (All Namespaces)**
```
🚢 kubetui Dashboard

[1] 🚢 Cluster    [2] 📂 Namespaces  [3] 📦 Pods
3 nodes           default             nginx-abc123     default
                  kube-system         mysql-def456     kube-system  
                  app-prod            redis-ghi789     app-prod
```

### **Filtered State (Selected Namespace)**
```
🚢 kubetui Dashboard | Namespace: app-prod

[1] 🚢 Cluster    [2] 📂 Namespaces  [3] 📦 Pods
3 nodes           default             redis-ghi789     2d
                  kube-system         app-backend      1d
                ▶ app-prod            app-frontend     3h
```

## 🎮 **How to Filter by Namespace**

### **Method 1: Direct Selection**
1. Press `2` or navigate to **Namespaces** card
2. Use `↑/↓` to select a namespace
3. Press `Enter` to filter by that namespace
4. All other cards now show only resources from selected namespace

### **Method 2: Navigation Mode**
1. Navigate to Namespaces card with arrow keys
2. Press `Enter` to enter navigation mode
3. Use `↑/↓` to browse namespaces
4. Press `Enter` on desired namespace to filter

### **Clear Filter**
- In Namespaces card navigation mode, press `r` to clear filter
- Returns to showing all namespaces

## ✅ **Visual Indicators**

### **Title Bar**
- **Default**: `🚢 kubetui Dashboard`
- **Filtered**: `🚢 kubetui Dashboard | Namespace: app-prod`

### **Namespace Card**
- **Selected namespace**: Shows `▶ app-prod` with pink highlighting
- **Other namespaces**: Normal display

### **Resource Cards**
When filtered by namespace:
- **Pods**: Shows pod age instead of namespace
- **Services**: Shows service type and port instead of namespace  
- **Deployments**: Shows deployment age instead of namespace
- **Cluster & Nodes**: Not affected by namespace filter

## 🎯 **Context-Aware Help Bar**

### **Normal Navigation**
- **Default**: `1-6: select card • ↑/↓/←/→: navigate • enter: browse resources • q: quit`
- **Filtered**: `1-6: select card • ↑/↓/←/→: navigate • enter: browse • ns: app-prod • q: quit`

### **Namespace Navigation**
- `↑/↓: scroll namespaces • enter: filter by namespace • r: clear filter • esc: back • q: quit`

### **Other Resource Navigation**
- `↑/↓: scroll resources • enter: open detail • esc: back to cards • q: quit`

## 🚀 **Try It Now**

```bash
# Build and run
make build
./bin/kubetui dashboard

# Workflow:
# 1. Press '2' to jump to Namespaces card
# 2. Use ↑/↓ to select a namespace
# 3. Press Enter to filter dashboard by that namespace
# 4. Notice how Pods, Services, and Deployments cards now show only resources from that namespace
# 5. Press '2' again, then 'r' to clear the filter
```

## 🎯 **Key Features**

- **Smart Filtering**: Only affects namespace-scoped resources (Pods, Services, Deployments)
- **Visual Feedback**: Clear indicators of selected namespace
- **Quick Access**: Direct namespace selection with number keys
- **Context-Aware**: Help text changes based on current state
- **Information Optimization**: Shows more relevant details when filtered
- **Easy Reset**: Simple filter clearing with 'r' key

This makes the dashboard **much more useful** for managing resources across different namespaces! 🎉