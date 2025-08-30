package coal

import (
	"context"
	"strings"
	"sync"
)

// Container container component
type Container struct {
	mu          sync.RWMutex
	theme       Theme
	state       State
	children    []Component
	title       string
	border      bool
	rounded     bool
	padding     int
	margin      int
	width       int
	height      int
	alignment   string // "left", "center", "right"
	borderStyle Style
}

// NewContainer creates a container
func NewContainer() *Container {
	return &Container{
		theme:     ThemeDefault,
		border:    true,
		padding:   1,
		alignment: "left",
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetTitle sets title
func (c *Container) SetTitle(title string) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.title = title
	c.markDirty()
	return c
}

// SetBorder sets border
func (c *Container) SetBorder(border bool) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.border = border
	c.markDirty()
	return c
}

// SetRounded sets rounded corners
func (c *Container) SetRounded(rounded bool) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.rounded = rounded
	c.markDirty()
	return c
}

// SetPadding sets padding
func (c *Container) SetPadding(padding int) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.padding = padding
	c.markDirty()
	return c
}

// SetMargin sets margin
func (c *Container) SetMargin(margin int) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.margin = margin
	c.markDirty()
	return c
}

// SetSize sets size
func (c *Container) SetSize(width, height int) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.width = width
	c.height = height
	c.markDirty()
	return c
}

// SetAlignment sets alignment
func (c *Container) SetAlignment(alignment string) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.alignment = alignment
	c.markDirty()
	return c
}

// AddChild adds child component
func (c *Container) AddChild(child Component) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.children = append(c.children, child)
	c.markDirty()
	return c
}

// RemoveChild removes child component
func (c *Container) RemoveChild(child Component) *Container {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, ch := range c.children {
		if ch == child {
			c.children = append(c.children[:i], c.children[i+1:]...)
			break
		}
	}
	c.markDirty()
	return c
}

// Render renders component
func (c *Container) Render(ctx context.Context) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.state.Visible {
		return ""
	}

	// Render child components
	var childContent strings.Builder
	for i, child := range c.children {
		if child == nil {
			continue
		}

		content := child.Render(ctx)
		if content != "" {
			if i > 0 {
				childContent.WriteString("\n")
			}
			childContent.WriteString(content)
		}
	}

	content := childContent.String()
	if content == "" {
		return ""
	}

	// Apply container styles
	if c.border {
		content = c.applyBorder(content)
	}

	if c.padding > 0 {
		content = c.applyPadding(content)
	}

	if c.alignment != "left" {
		content = c.applyAlignment(content)
	}

	if c.margin > 0 {
		content = c.applyMargin(content)
	}

	return content
}

// applyBorder applies border
func (c *Container) applyBorder(content string) string {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 {
		return ""
	}

	// Calculate maximum width
	maxWidth := 0
	for _, line := range lines {
		width := DisplayWidth(line)
		if width > maxWidth {
			maxWidth = width
		}
	}

	// Use fixed width if set
	if c.width > 0 {
		maxWidth = c.width - 2 // Subtract border width
	}

	var result strings.Builder
	borderStyle := c.theme.Border()
	if c.borderStyle.FgColor != ColorDefault {
		borderStyle = c.borderStyle
	}

	// Top border
	var topLeft, topRight, horizontal string
	if c.rounded {
		topLeft, topRight = "╭", "╮"
	} else {
		topLeft, topRight = "┌", "┐"
	}
	horizontal = "─"

	topBorder := borderStyle.Apply(topLeft)

	// Add title
	if c.title != "" {
		titleText := " " + c.title + " "
		titleWidth := DisplayWidth(titleText)
		remainingWidth := maxWidth - titleWidth

		if remainingWidth > 0 {
			leftPad := remainingWidth / 2
			rightPad := remainingWidth - leftPad
			topBorder += borderStyle.Apply(strings.Repeat(horizontal, leftPad))
			topBorder += c.theme.Focused().Apply(titleText)
			topBorder += borderStyle.Apply(strings.Repeat(horizontal, rightPad))
		} else {
			topBorder += borderStyle.Apply(strings.Repeat(horizontal, maxWidth))
		}
	} else {
		topBorder += borderStyle.Apply(strings.Repeat(horizontal, maxWidth))
	}

	topBorder += borderStyle.Apply(topRight)
	result.WriteString(topBorder)
	result.WriteString("\n")

	// Content lines
	vertical := "│"
	for _, line := range lines {
		result.WriteString(borderStyle.Apply(vertical))

		lineWidth := DisplayWidth(line)
		if lineWidth > maxWidth {
			line = TruncateString(line, maxWidth)
		} else if lineWidth < maxWidth {
			line = PadString(line, maxWidth, ' ')
		}

		result.WriteString(line)
		result.WriteString(borderStyle.Apply(vertical))
		result.WriteString("\n")
	}

	// Bottom border
	var bottomLeft, bottomRight string
	if c.rounded {
		bottomLeft, bottomRight = "╰", "╯"
	} else {
		bottomLeft, bottomRight = "└", "┘"
	}

	bottomBorder := borderStyle.Apply(bottomLeft)
	bottomBorder += borderStyle.Apply(strings.Repeat(horizontal, maxWidth))
	bottomBorder += borderStyle.Apply(bottomRight)
	result.WriteString(bottomBorder)

	return result.String()
}

// applyPadding applies padding
func (c *Container) applyPadding(content string) string {
	if c.padding <= 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	var result strings.Builder

	// Add top padding
	for i := 0; i < c.padding; i++ {
		result.WriteString("\n")
	}

	// Add left and right padding
	padding := strings.Repeat(" ", c.padding)
	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}
		result.WriteString(padding + line + padding)
	}

	// Add bottom padding
	for i := 0; i < c.padding; i++ {
		result.WriteString("\n")
	}

	return result.String()
}

// applyAlignment applies alignment
func (c *Container) applyAlignment(content string) string {
	if c.width <= 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	var result strings.Builder

	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}

		alignedLine := Text.AlignText(line, c.width, c.alignment)
		result.WriteString(alignedLine)
	}

	return result.String()
}

// applyMargin applies margin
func (c *Container) applyMargin(content string) string {
	if c.margin <= 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	var result strings.Builder

	// Add top margin
	for i := 0; i < c.margin; i++ {
		result.WriteString("\n")
	}

	// Add left margin
	margin := strings.Repeat(" ", c.margin)
	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}
		result.WriteString(margin + line)
	}

	// Add bottom margin
	for i := 0; i < c.margin; i++ {
		result.WriteString("\n")
	}

	return result.String()
}

// HandleEvent handles events
func (c *Container) HandleEvent(event Event) error {
	c.mu.RLock()
	children := make([]Component, len(c.children))
	copy(children, c.children)
	c.mu.RUnlock()

	// Pass events to child components
	for _, child := range children {
		if child != nil {
			if err := child.HandleEvent(event); err != nil {
				return err
			}
		}
	}

	return nil
}

// SetTheme sets theme
func (c *Container) SetTheme(theme Theme) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.theme = theme

	// Set theme for child components
	for _, child := range c.children {
		if child != nil {
			child.SetTheme(theme)
		}
	}

	c.markDirty()
}

// State gets state
func (c *Container) State() State {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.state
}

// SetState sets state
func (c *Container) SetState(state State) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.state = state
}

// markDirty marks as needing re-render
func (c *Container) markDirty() {
	c.state.Dirty = true
}

// VStack vertical stack layout
type VStack struct {
	mu        sync.RWMutex
	theme     Theme
	state     State
	children  []Component
	spacing   int
	alignment string
	width     int
}

// NewVStack creates vertical stack layout
func NewVStack() *VStack {
	return &VStack{
		theme:     ThemeDefault,
		spacing:   0,
		alignment: "left",
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetSpacing sets spacing
func (v *VStack) SetSpacing(spacing int) *VStack {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.spacing = spacing
	v.markDirty()
	return v
}

// SetAlignment sets alignment
func (v *VStack) SetAlignment(alignment string) *VStack {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.alignment = alignment
	v.markDirty()
	return v
}

// SetWidth sets width
func (v *VStack) SetWidth(width int) *VStack {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.width = width
	v.markDirty()
	return v
}

// AddChild adds child component
func (v *VStack) AddChild(child Component) *VStack {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.children = append(v.children, child)
	v.markDirty()
	return v
}

// Render renders component
func (v *VStack) Render(ctx context.Context) string {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if !v.state.Visible {
		return ""
	}

	var result strings.Builder

	for i, child := range v.children {
		if child == nil {
			continue
		}

		content := child.Render(ctx)
		if content == "" {
			continue
		}

		// Add spacing
		if i > 0 && v.spacing > 0 {
			for j := 0; j < v.spacing; j++ {
				result.WriteString("\n")
			}
		} else if i > 0 {
			result.WriteString("\n")
		}

		// Apply alignment
		if v.width > 0 && v.alignment != "left" {
			lines := strings.Split(content, "\n")
			for k, line := range lines {
				if k > 0 {
					result.WriteString("\n")
				}
				alignedLine := Text.AlignText(line, v.width, v.alignment)
				result.WriteString(alignedLine)
			}
		} else {
			result.WriteString(content)
		}
	}

	return result.String()
}

// HandleEvent handles events
func (v *VStack) HandleEvent(event Event) error {
	v.mu.RLock()
	children := make([]Component, len(v.children))
	copy(children, v.children)
	v.mu.RUnlock()

	for _, child := range children {
		if child != nil {
			if err := child.HandleEvent(event); err != nil {
				return err
			}
		}
	}

	return nil
}

// SetTheme sets theme
func (v *VStack) SetTheme(theme Theme) {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.theme = theme

	for _, child := range v.children {
		if child != nil {
			child.SetTheme(theme)
		}
	}

	v.markDirty()
}

// State gets state
func (v *VStack) State() State {
	v.mu.RLock()
	defer v.mu.RUnlock()

	return v.state
}

// SetState sets state
func (v *VStack) SetState(state State) {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.state = state
}

// markDirty marks as needing re-render
func (v *VStack) markDirty() {
	v.state.Dirty = true
}

// HStack horizontal stack layout
type HStack struct {
	mu        sync.RWMutex
	theme     Theme
	state     State
	children  []Component
	spacing   int
	alignment string
	height    int
}

// NewHStack creates horizontal stack layout
func NewHStack() *HStack {
	return &HStack{
		theme:     ThemeDefault,
		spacing:   1,
		alignment: "top",
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetSpacing sets spacing
func (h *HStack) SetSpacing(spacing int) *HStack {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.spacing = spacing
	h.markDirty()
	return h
}

// SetAlignment sets alignment
func (h *HStack) SetAlignment(alignment string) *HStack {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.alignment = alignment
	h.markDirty()
	return h
}

// AddChild adds child component
func (h *HStack) AddChild(child Component) *HStack {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.children = append(h.children, child)
	h.markDirty()
	return h
}

// Render renders component
func (h *HStack) Render(ctx context.Context) string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.state.Visible {
		return ""
	}

	// Render all child components and get their line arrays
	var childLines [][]string
	maxHeight := 0

	for _, child := range h.children {
		if child == nil {
			continue
		}

		content := child.Render(ctx)
		if content == "" {
			childLines = append(childLines, []string{})
			continue
		}

		lines := strings.Split(content, "\n")
		childLines = append(childLines, lines)

		if len(lines) > maxHeight {
			maxHeight = len(lines)
		}
	}

	if len(childLines) == 0 {
		return ""
	}

	// Horizontal combination
	var result strings.Builder
	spacing := strings.Repeat(" ", h.spacing)

	for row := 0; row < maxHeight; row++ {
		for i, lines := range childLines {
			if i > 0 {
				result.WriteString(spacing)
			}

			var line string
			if row < len(lines) {
				line = lines[row]
			} else {
				// Fill empty lines to maintain alignment
				if len(lines) > 0 {
					// Use first line width as reference
					width := DisplayWidth(lines[0])
					line = strings.Repeat(" ", width)
				}
			}

			result.WriteString(line)
		}

		if row < maxHeight-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

// HandleEvent handles events
func (h *HStack) HandleEvent(event Event) error {
	h.mu.RLock()
	children := make([]Component, len(h.children))
	copy(children, h.children)
	h.mu.RUnlock()

	for _, child := range children {
		if child != nil {
			if err := child.HandleEvent(event); err != nil {
				return err
			}
		}
	}

	return nil
}

// SetTheme sets theme
func (h *HStack) SetTheme(theme Theme) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.theme = theme

	for _, child := range h.children {
		if child != nil {
			child.SetTheme(theme)
		}
	}

	h.markDirty()
}

// State gets state
func (h *HStack) State() State {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.state
}

// SetState sets state
func (h *HStack) SetState(state State) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.state = state
}

// markDirty marks as needing re-render
func (h *HStack) markDirty() {
	h.state.Dirty = true
}

// Split split layout component
type Split struct {
	mu          sync.RWMutex
	theme       Theme
	state       State
	left        Component
	right       Component
	ratio       float64 // Left side ratio 0.0-1.0
	orientation string  // "horizontal" or "vertical"
	separator   bool
	width       int
	height      int
}

// NewSplit creates split layout
func NewSplit() *Split {
	return &Split{
		theme:       ThemeDefault,
		ratio:       0.5,
		orientation: "horizontal",
		separator:   true,
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetLeft sets left component
func (s *Split) SetLeft(component Component) *Split {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.left = component
	s.markDirty()
	return s
}

// SetRight sets right component
func (s *Split) SetRight(component Component) *Split {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.right = component
	s.markDirty()
	return s
}

// SetRatio sets split ratio
func (s *Split) SetRatio(ratio float64) *Split {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ratio < 0.1 {
		ratio = 0.1
	} else if ratio > 0.9 {
		ratio = 0.9
	}

	s.ratio = ratio
	s.markDirty()
	return s
}

// SetOrientation sets orientation
func (s *Split) SetOrientation(orientation string) *Split {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.orientation = orientation
	s.markDirty()
	return s
}

// SetSeparator sets whether to show separator
func (s *Split) SetSeparator(separator bool) *Split {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.separator = separator
	s.markDirty()
	return s
}

// SetSize sets size
func (s *Split) SetSize(width, height int) *Split {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.width = width
	s.height = height
	s.markDirty()
	return s
}

// Render renders component
func (s *Split) Render(ctx context.Context) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.state.Visible {
		return ""
	}

	if s.left == nil || s.right == nil {
		return ""
	}

	leftContent := s.left.Render(ctx)
	rightContent := s.right.Render(ctx)

	if s.orientation == "vertical" {
		return s.renderVerticalSplit(leftContent, rightContent)
	} else {
		return s.renderHorizontalSplit(leftContent, rightContent)
	}
}

// renderHorizontalSplit renders horizontal split
func (s *Split) renderHorizontalSplit(leftContent, rightContent string) string {
	leftLines := strings.Split(leftContent, "\n")
	rightLines := strings.Split(rightContent, "\n")

	// Calculate width
	var leftWidth, rightWidth int
	if s.width > 0 {
		totalWidth := s.width
		if s.separator {
			totalWidth -= 1 // Separator takes 1 character
		}
		leftWidth = int(float64(totalWidth) * s.ratio)
		rightWidth = totalWidth - leftWidth
	} else {
		// Auto calculate width
		for _, line := range leftLines {
			width := DisplayWidth(line)
			if width > leftWidth {
				leftWidth = width
			}
		}
		for _, line := range rightLines {
			width := DisplayWidth(line)
			if width > rightWidth {
				rightWidth = width
			}
		}
	}

	// Unify height
	maxHeight := len(leftLines)
	if len(rightLines) > maxHeight {
		maxHeight = len(rightLines)
	}

	// Fill line count
	for len(leftLines) < maxHeight {
		leftLines = append(leftLines, "")
	}
	for len(rightLines) < maxHeight {
		rightLines = append(rightLines, "")
	}

	var result strings.Builder
	separatorChar := "│"
	if s.separator {
		separatorChar = s.theme.Border().Apply("│")
	}

	for i := 0; i < maxHeight; i++ {
		// Left content
		leftLine := leftLines[i]
		if DisplayWidth(leftLine) > leftWidth {
			leftLine = TruncateString(leftLine, leftWidth)
		} else {
			leftLine = PadString(leftLine, leftWidth, ' ')
		}
		result.WriteString(leftLine)

		// Separator
		if s.separator {
			result.WriteString(separatorChar)
		}

		// Right content
		rightLine := rightLines[i]
		if DisplayWidth(rightLine) > rightWidth {
			rightLine = TruncateString(rightLine, rightWidth)
		}
		result.WriteString(rightLine)

		if i < maxHeight-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

// renderVerticalSplit renders vertical split
func (s *Split) renderVerticalSplit(topContent, bottomContent string) string {
	topLines := strings.Split(topContent, "\n")
	bottomLines := strings.Split(bottomContent, "\n")

	var result strings.Builder

	// Top content
	for i, line := range topLines {
		if i > 0 {
			result.WriteString("\n")
		}
		result.WriteString(line)
	}

	// Separator
	if s.separator {
		result.WriteString("\n")
		separatorWidth := s.width
		if separatorWidth <= 0 {
			separatorWidth = 40
		}
		separator := s.theme.Border().Apply(strings.Repeat("─", separatorWidth))
		result.WriteString(separator)
	}

	// Bottom content
	for _, line := range bottomLines {
		result.WriteString("\n")
		result.WriteString(line)
	}

	return result.String()
}

// HandleEvent handles events
func (s *Split) HandleEvent(event Event) error {
	s.mu.RLock()
	left := s.left
	right := s.right
	s.mu.RUnlock()

	// Pass events to child components
	if left != nil {
		if err := left.HandleEvent(event); err != nil {
			return err
		}
	}

	if right != nil {
		if err := right.HandleEvent(event); err != nil {
			return err
		}
	}

	return nil
}

// SetTheme sets theme
func (s *Split) SetTheme(theme Theme) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.theme = theme

	if s.left != nil {
		s.left.SetTheme(theme)
	}
	if s.right != nil {
		s.right.SetTheme(theme)
	}

	s.markDirty()
}

// State gets state
func (s *Split) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.state
}

// SetState sets state
func (s *Split) SetState(state State) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = state
}

// markDirty marks as needing re-render
func (s *Split) markDirty() {
	s.state.Dirty = true
}
