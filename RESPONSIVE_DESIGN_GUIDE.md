# 🔄 kubetui Responsive Terminal Design

## 🚀 **What's Fixed - Terminal Resize Issues**

The dashboard now **gracefully handles terminal resize events** and adapts smoothly to different screen sizes!

## ✅ **Responsive Features**

### **🔧 Smart Size Detection**
- **Minimum requirements**: 90 columns × 15 rows
- **Graceful degradation**: Clear error messages for too-small terminals
- **Dynamic scaling**: Cards adapt to available space

### **📱 Responsive Card Layout**

#### **Terminal Width Adaptations:**
```bash
# Small terminal (90-99 cols)
Card width: 22 chars, Height: 8 rows, Resources: 3 visible

# Medium terminal (100-139 cols) 
Card width: 25-35 chars, Height: 9 rows, Resources: 4 visible

# Large terminal (140+ cols)
Card width: 35-45 chars, Height: 11 rows, Resources: 5 visible
```

### **📏 Dynamic Content Scaling**

**Card Dimensions:**
- **Width**: Auto-calculated based on terminal width
- **Height**: Responsive (8-11 rows based on terminal height)
- **Content**: More/fewer resources shown based on available space

**Text Adaptations:**
- **Title truncation**: Long namespace names get "..." when needed
- **Help text**: Shortened for narrow terminals
- **Resource names**: Auto-truncated to fit card width

### **⚠️ Minimum Size Warnings**

**Too Narrow (< 90 cols):**
```
Terminal too small (width: 85)
Minimum required: 90 columns
Please resize your terminal
```

**Too Short (< 15 rows):**
```
Terminal too small (height: 12)
Minimum required: 15 rows  
Please resize your terminal
```

## 🎮 **Responsive Help System**

### **Full Width Terminals (100+ cols)**
```
1-6: select card • ↑/↓/←/→: navigate • enter: browse resources • q: quit
```

### **Narrow Terminals (< 100 cols)**  
```
1-6: cards • arrows: nav • enter: open • q: quit
```

## ✅ **Tested Scenarios**

### **Large Terminal (140×40)**
- 3 cards per row with max width (45 chars)
- 11 rows tall cards with 5 visible resources each
- Full help text displayed

### **Medium Terminal (100×25)**
- 3 cards per row with medium width (30 chars)  
- 9 rows tall cards with 4 visible resources each
- Full help text displayed

### **Small Terminal (90×20)**
- 3 cards per row with min width (22 chars)
- 8 rows tall cards with 3 visible resources each
- Shortened help text

### **Too Small Terminal (80×15)**
- Clear error message displayed
- Instructions to resize terminal
- No broken layout

## 🔄 **Real-time Resize Handling**

**What happens when you resize:**
1. **Instant adaptation**: Layout recalculates immediately
2. **Preserved state**: Navigation position and selections maintained
3. **Smooth scaling**: Cards grow/shrink proportionally
4. **Content adjustment**: More/fewer resources shown as space allows
5. **Help text updates**: Context help adapts to new width

## 🚀 **Try Different Sizes**

```bash
# Build and test
make build
./bin/kubetui dashboard

# Test resize behavior:
# 1. Start with normal terminal size
# 2. Make terminal very wide → cards get wider, show more resources
# 3. Make terminal narrow → cards get smaller, help text shortens  
# 4. Make terminal very small → get helpful resize message
# 5. Resize back to normal → everything adapts smoothly
```

## 🎯 **Key Benefits**

- **No more broken layouts** when terminal resizes
- **Optimal space usage** on any screen size
- **Readable content** regardless of terminal dimensions  
- **Graceful degradation** for very small terminals
- **Preserved functionality** across all supported sizes
- **Real-time adaptation** without restart needed

The dashboard now works beautifully on everything from small laptop screens to large desktop monitors! 🎉