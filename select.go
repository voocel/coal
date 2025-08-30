package coal

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Option represents a selectable item
type Option[T any] struct {
	Value    T      // Option value
	Label    string // Display label
	Hint     string // Hint text
	Disabled bool   // Whether disabled
}

// Select represents a single selection component
type Select[T any] struct {
	mu              sync.RWMutex
	theme           Theme
	state           State
	message         string
	options         []Option[T]
	selectedIndex   int
	maxItems        int
	scrollOffset    int
	width           int
	searchable      bool
	searchQuery     string
	filteredIndices []int
	onSubmit        func(T)
	onCancel        func()
	onChange        func(T)
}

// NewSelect creates a new select component
func NewSelect[T any]() *Select[T] {
	return &Select[T]{
		theme:           ThemeDefault,
		selectedIndex:   0,
		maxItems:        10,
		width:           40,
		filteredIndices: make([]int, 0),
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetMessage sets the message text
func (s *Select[T]) SetMessage(message string) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.message = message
	s.markDirty()
	return s
}

// AddOption adds an option to the select
func (s *Select[T]) AddOption(value T, label, hint string) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.options = append(s.options, Option[T]{
		Value: value,
		Label: label,
		Hint:  hint,
	})

	s.updateFilteredIndices()
	s.markDirty()
	return s
}

// SetOptions sets all options for the select
func (s *Select[T]) SetOptions(options []Option[T]) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.options = options
	s.selectedIndex = 0
	s.updateFilteredIndices()
	s.markDirty()
	return s
}

// SetMaxItems sets the maximum number of items to display
func (s *Select[T]) SetMaxItems(maxItems int) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.maxItems = maxItems
	s.markDirty()
	return s
}

// SetWidth sets the component width
func (s *Select[T]) SetWidth(width int) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.width = width
	s.markDirty()
	return s
}

// SetSearchable sets whether the select is searchable
func (s *Select[T]) SetSearchable(searchable bool) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.searchable = searchable
	s.markDirty()
	return s
}

// OnSubmit sets the submit callback
func (s *Select[T]) OnSubmit(callback func(T)) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.onSubmit = callback
	return s
}

// OnCancel sets the cancel callback
func (s *Select[T]) OnCancel(callback func()) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.onCancel = callback
	return s
}

// OnChange sets the selection change callback
func (s *Select[T]) OnChange(callback func(T)) *Select[T] {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.onChange = callback
	return s
}

// Render renders the select component
func (s *Select[T]) Render(ctx context.Context) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.state.Visible {
		return ""
	}

	var result strings.Builder

	// Render message
	if s.message != "" {
		messageStyle := s.theme.Foreground()
		if s.state.Focused {
			messageStyle = s.theme.Focused()
		}
		result.WriteString(messageStyle.Apply(s.message))
		result.WriteString("\n")
	}

	// Render search box
	if s.searchable {
		searchStyle := s.theme.Border()
		if s.state.Focused {
			searchStyle = s.theme.Focused()
		}

		searchBox := s.renderSearchBox(searchStyle)
		result.WriteString(searchBox)
		result.WriteString("\n")
	}

	// Render options list
	optionsList := s.renderOptions()
	result.WriteString(optionsList)

	return result.String()
}

// renderSearchBox renders the search box
func (s *Select[T]) renderSearchBox(style Style) string {
	searchPrompt := "Search: "
	searchContent := s.searchQuery

	if s.state.Focused {
		// Add cursor
		searchContent += "█"
	}

	contentWidth := s.width - len(searchPrompt) - 4
	if len(searchContent) > contentWidth {
		searchContent = searchContent[:contentWidth]
	} else {
		searchContent = PadString(searchContent, contentWidth, ' ')
	}

	topBorder := style.Apply("┌─ " + searchPrompt + strings.Repeat("─", s.width-len(searchPrompt)-3) + "┐")
	contentLine := style.Apply("│") + " " + searchContent + " " + style.Apply("│")
	bottomBorder := style.Apply("├" + strings.Repeat("─", s.width-2) + "┤")

	return topBorder + "\n" + contentLine + "\n" + bottomBorder
}

// renderOptions renders the options list
func (s *Select[T]) renderOptions() string {
	if len(s.filteredIndices) == 0 {
		return s.theme.Secondary().Apply("No options available")
	}

	var result strings.Builder

	visibleCount := Min(s.maxItems, len(s.filteredIndices))
	startIdx := s.scrollOffset
	endIdx := Min(startIdx+visibleCount, len(s.filteredIndices))

	for i := startIdx; i < endIdx; i++ {
		optionIndex := s.filteredIndices[i]
		option := s.options[optionIndex]

		isSelected := i == s.selectedIndex
		isDisabled := option.Disabled

		line := s.renderOption(option, isSelected, isDisabled, i == startIdx, i == endIdx-1)
		result.WriteString(line)

		if i < endIdx-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

// renderOption renders a single option
func (s *Select[T]) renderOption(option Option[T], isSelected, isDisabled, isFirst, isLast bool) string {
	var style Style
	var prefix string

	// Determine style and prefix
	if isDisabled {
		style = s.theme.Secondary().SetDim(true)
		prefix = "  "
	} else if isSelected {
		style = s.theme.Focused()
		prefix = "▶ "
	} else {
		style = s.theme.Foreground()
		prefix = "  "
	}

	content := prefix + option.Label

	// Add hint information
	if option.Hint != "" {
		hintStyle := s.theme.Secondary()
		content += " " + hintStyle.Apply("("+option.Hint+")")
	}

	// Truncate or pad
	contentWidth := s.width - 4
	if DisplayWidth(String.RemoveAnsiCodes(content)) > contentWidth {
		content = TruncateString(content, contentWidth)
	}

	// Build borders
	var leftBorder, rightBorder string
	if isSelected && s.state.Focused {
		leftBorder = s.theme.Focused().Apply("│")
		rightBorder = s.theme.Focused().Apply("│")
	} else {
		leftBorder = s.theme.Border().Apply("│")
		rightBorder = s.theme.Border().Apply("│")
	}

	// Pad content to appropriate width
	paddedContent := PadString(content, contentWidth, ' ')

	return leftBorder + " " + style.Apply(paddedContent) + " " + rightBorder
}

// updateFilteredIndices updates the filtered indices
func (s *Select[T]) updateFilteredIndices() {
	s.filteredIndices = s.filteredIndices[:0]

	if s.searchQuery == "" {
		// No search query, show all options
		for i := range s.options {
			s.filteredIndices = append(s.filteredIndices, i)
		}
	} else {
		// Filter options
		query := strings.ToLower(s.searchQuery)
		for i, option := range s.options {
			if strings.Contains(strings.ToLower(option.Label), query) {
				s.filteredIndices = append(s.filteredIndices, i)
			}
		}
	}

	// Adjust selected index
	if s.selectedIndex >= len(s.filteredIndices) {
		s.selectedIndex = Max(0, len(s.filteredIndices)-1)
	}
}

// HandleEvent handles events
func (s *Select[T]) HandleEvent(event Event) error {
	if event.Type != EventTypeKey {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := event.Key

	// Special handling in search mode
	if s.searchable && s.state.Type == StateActive {
		if key.Name == "backspace" {
			return s.handleSearchBackspace()
		} else if key.Rune != 0 && InputU.IsPrintable(key.Rune) {
			return s.handleSearchInput(key.Rune)
		}
	}

	// General key handling
	switch {
	case IsEnterPressed(key):
		return s.handleSubmit()
	case IsEscapePressed(key):
		return s.handleCancel()
	case IsCtrlC(key):
		return s.handleCancel()
	case key.Name == "up" || key.Name == "k":
		return s.handleUp()
	case key.Name == "down" || key.Name == "j":
		return s.handleDown()
	case key.Name == "home":
		return s.handleHome()
	case key.Name == "end":
		return s.handleEnd()
	case key.Name == "pageup":
		return s.handlePageUp()
	case key.Name == "pagedown":
		return s.handlePageDown()
	}

	return nil
}

// handleSubmit handles submission
func (s *Select[T]) handleSubmit() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	optionIndex := s.filteredIndices[s.selectedIndex]
	selectedOption := s.options[optionIndex]

	if selectedOption.Disabled {
		return nil
	}

	s.state.Type = StateSubmit
	s.state.Value = selectedOption.Value
	s.markDirty()

	if s.onSubmit != nil {
		go s.onSubmit(selectedOption.Value)
	}

	return nil
}

// handleCancel handles cancellation
func (s *Select[T]) handleCancel() error {
	s.state.Type = StateCancel
	s.markDirty()

	if s.onCancel != nil {
		go s.onCancel()
	}

	return nil
}

// handleUp handles upward movement
func (s *Select[T]) handleUp() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	s.selectedIndex--
	if s.selectedIndex < 0 {
		s.selectedIndex = len(s.filteredIndices) - 1
	}

	// Adjust scroll offset
	if s.selectedIndex < s.scrollOffset {
		s.scrollOffset = s.selectedIndex
	} else if s.selectedIndex >= s.scrollOffset+s.maxItems {
		s.scrollOffset = s.selectedIndex - s.maxItems + 1
	}

	s.markDirty()
	s.notifyChange()
	return nil
}

// handleDown handles downward movement
func (s *Select[T]) handleDown() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	s.selectedIndex++
	if s.selectedIndex >= len(s.filteredIndices) {
		s.selectedIndex = 0
	}

	// Adjust scroll offset
	if s.selectedIndex < s.scrollOffset {
		s.scrollOffset = s.selectedIndex
	} else if s.selectedIndex >= s.scrollOffset+s.maxItems {
		s.scrollOffset = s.selectedIndex - s.maxItems + 1
	}

	s.markDirty()
	s.notifyChange()
	return nil
}

// handleHome handles Home key
func (s *Select[T]) handleHome() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	s.selectedIndex = 0
	s.scrollOffset = 0
	s.markDirty()
	s.notifyChange()
	return nil
}

// handleEnd handles End key
func (s *Select[T]) handleEnd() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	s.selectedIndex = len(s.filteredIndices) - 1
	s.scrollOffset = Max(0, len(s.filteredIndices)-s.maxItems)
	s.markDirty()
	s.notifyChange()
	return nil
}

// handlePageUp handles PageUp key
func (s *Select[T]) handlePageUp() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	s.selectedIndex -= s.maxItems
	if s.selectedIndex < 0 {
		s.selectedIndex = 0
	}

	s.scrollOffset = Max(0, s.selectedIndex-s.maxItems/2)
	s.markDirty()
	s.notifyChange()
	return nil
}

// handlePageDown handles PageDown key
func (s *Select[T]) handlePageDown() error {
	if len(s.filteredIndices) == 0 {
		return nil
	}

	s.selectedIndex += s.maxItems
	if s.selectedIndex >= len(s.filteredIndices) {
		s.selectedIndex = len(s.filteredIndices) - 1
	}

	s.scrollOffset = Min(Max(0, len(s.filteredIndices)-s.maxItems), s.selectedIndex-s.maxItems/2)
	s.markDirty()
	s.notifyChange()
	return nil
}

// handleSearchInput handles search input
func (s *Select[T]) handleSearchInput(char rune) error {
	s.searchQuery += string(char)
	s.updateFilteredIndices()
	s.selectedIndex = 0
	s.scrollOffset = 0
	s.markDirty()
	return nil
}

// handleSearchBackspace handles search backspace
func (s *Select[T]) handleSearchBackspace() error {
	if len(s.searchQuery) > 0 {
		runes := []rune(s.searchQuery)
		s.searchQuery = string(runes[:len(runes)-1])
		s.updateFilteredIndices()
		s.selectedIndex = 0
		s.scrollOffset = 0
		s.markDirty()
	}
	return nil
}

// notifyChange notifies selection change
func (s *Select[T]) notifyChange() {
	if s.onChange != nil && len(s.filteredIndices) > 0 {
		optionIndex := s.filteredIndices[s.selectedIndex]
		selectedOption := s.options[optionIndex]
		go s.onChange(selectedOption.Value)
	}
}

// SetTheme sets the theme
func (s *Select[T]) SetTheme(theme Theme) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.theme = theme
	s.markDirty()
}

// State returns the current state
func (s *Select[T]) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.state
}

// SetState sets the state
func (s *Select[T]) SetState(state State) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = state
}

// Focus gives focus to the component
func (s *Select[T]) Focus() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Focused = true
	s.state.Type = StateActive
	s.markDirty()
}

// Blur removes focus from the component
func (s *Select[T]) Blur() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Focused = false
	if s.state.Type == StateActive {
		s.state.Type = StateInitial
	}
	s.markDirty()
}

// GetSelectedValue returns the selected value
func (s *Select[T]) GetSelectedValue() (T, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.filteredIndices) == 0 {
		var zero T
		return zero, false
	}

	optionIndex := s.filteredIndices[s.selectedIndex]
	return s.options[optionIndex].Value, true
}

// markDirty marks the component as needing re-render
func (s *Select[T]) markDirty() {
	s.state.Dirty = true
}

// MultiSelect represents a multi-selection component
type MultiSelect[T any] struct {
	*Select[T]
	selectedValues    map[int]bool
	onSelectionChange func([]T)
}

// NewMultiSelect creates a new multi-select component
func NewMultiSelect[T any]() *MultiSelect[T] {
	selectComponent := NewSelect[T]()
	return &MultiSelect[T]{
		Select:         selectComponent,
		selectedValues: make(map[int]bool),
	}
}

// OnSelectionChange sets the selection change callback
func (m *MultiSelect[T]) OnSelectionChange(callback func([]T)) *MultiSelect[T] {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.onSelectionChange = callback
	return m
}

// HandleEvent handles events for multi-select
func (m *MultiSelect[T]) HandleEvent(event Event) error {
	if event.Type != EventTypeKey {
		return nil
	}

	key := event.Key

	// Space key toggles selection
	if key.Name == "space" {
		return m.handleToggleSelection()
	}

	// Other keys handled by parent class
	return m.Select.HandleEvent(event)
}

// handleToggleSelection handles selection toggle
func (m *MultiSelect[T]) handleToggleSelection() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.filteredIndices) == 0 {
		return nil
	}

	optionIndex := m.filteredIndices[m.selectedIndex]
	option := m.options[optionIndex]

	if option.Disabled {
		return nil
	}

	// Toggle selection state
	if m.selectedValues[optionIndex] {
		delete(m.selectedValues, optionIndex)
	} else {
		m.selectedValues[optionIndex] = true
	}

	m.markDirty()
	m.notifySelectionChange()
	return nil
}

// notifySelectionChange notifies selection changes
func (m *MultiSelect[T]) notifySelectionChange() {
	if m.onSelectionChange != nil {
		var selected []T
		for optionIndex := range m.selectedValues {
			if optionIndex < len(m.options) {
				selected = append(selected, m.options[optionIndex].Value)
			}
		}
		go m.onSelectionChange(selected)
	}
}

// GetSelectedValues returns all selected values
func (m *MultiSelect[T]) GetSelectedValues() []T {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var selected []T
	for optionIndex := range m.selectedValues {
		if optionIndex < len(m.options) {
			selected = append(selected, m.options[optionIndex].Value)
		}
	}
	return selected
}

// renderOption overrides option rendering to show selection state
func (m *MultiSelect[T]) renderOption(option Option[T], isSelected, isDisabled, isFirst, isLast bool) string {
	// Find current option index
	var optionIndex int
	for i, opt := range m.options {
		if fmt.Sprintf("%v", opt.Value) == fmt.Sprintf("%v", option.Value) {
			optionIndex = i
			break
		}
	}

	var style Style
	var prefix string

	// Determine style and prefix
	isChecked := m.selectedValues[optionIndex]

	if isDisabled {
		style = m.theme.Secondary().SetDim(true)
		prefix = "□ "
	} else if isChecked {
		style = m.theme.Success()
		prefix = "■ "
	} else {
		style = m.theme.Foreground()
		prefix = "□ "
	}

	// If current item is selected (cursor here), add indicator
	if isSelected {
		prefix = "▶" + prefix
		if m.state.Focused {
			style = m.theme.Focused()
		}
	} else {
		prefix = " " + prefix
	}

	content := prefix + option.Label
	if option.Hint != "" {
		hintStyle := m.theme.Secondary()
		content += " " + hintStyle.Apply("("+option.Hint+")")
	}

	// Truncate or pad
	contentWidth := m.width - 4
	if DisplayWidth(String.RemoveAnsiCodes(content)) > contentWidth {
		content = TruncateString(content, contentWidth)
	}

	// Build borders
	var leftBorder, rightBorder string
	if isSelected && m.state.Focused {
		leftBorder = m.theme.Focused().Apply("│")
		rightBorder = m.theme.Focused().Apply("│")
	} else {
		leftBorder = m.theme.Border().Apply("│")
		rightBorder = m.theme.Border().Apply("│")
	}

	// Pad content to appropriate width
	paddedContent := PadString(content, contentWidth, ' ')

	return leftBorder + " " + style.Apply(paddedContent) + " " + rightBorder
}
