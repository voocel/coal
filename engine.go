package coal

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-runewidth"
)

// RenderEngine implements the rendering engine
type RenderEngine struct {
	mu           sync.RWMutex
	terminal     Terminal
	components   []Component
	lastFrame    []string
	currentFrame []string
	width        int
	height       int
	running      bool
	stopCh       chan struct{}
	renderCh     chan struct{}
	frameRate    time.Duration
	ctx          context.Context
	cancel       context.CancelFunc
	eventBus     *EventBus
	stateManager *StateManager
	bufferPool   *BufferPool
	diffCache    *DiffCache
}

func NewRenderEngine() *RenderEngine {
	ctx, cancel := context.WithCancel(context.Background())

	return &RenderEngine{
		components:   make([]Component, 0),
		lastFrame:    make([]string, 0),
		currentFrame: make([]string, 0),
		stopCh:       make(chan struct{}),
		renderCh:     make(chan struct{}, 1),
		frameRate:    time.Millisecond * 16, // ~60fps
		ctx:          ctx,
		cancel:       cancel,
		eventBus:     NewEventBus(1000),
		stateManager: NewStateManager(),
		bufferPool:   NewBufferPool(),
		diffCache:    NewDiffCache(100),
	}
}

func (re *RenderEngine) Start(ctx context.Context) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	if re.running {
		return fmt.Errorf("render engine is already running")
	}

	if re.terminal == nil {
		return fmt.Errorf("terminal is not set")
	}

	width, height, err := re.terminal.Size()
	if err != nil {
		return fmt.Errorf("failed to get terminal size: %w", err)
	}

	re.width, re.height = width, height
	re.running = true

	if err := re.terminal.EnableRawMode(); err != nil {
		return fmt.Errorf("failed to enable raw mode: %w", err)
	}

	if err := re.terminal.Writer().HideCursor(); err != nil {
		return fmt.Errorf("failed to hide cursor: %w", err)
	}

	re.eventBus.Start()
	go re.renderLoop()
	go re.inputLoop()

	return nil
}

func (re *RenderEngine) Stop() error {
	re.mu.Lock()
	defer re.mu.Unlock()

	if !re.running {
		return nil
	}

	re.running = false

	close(re.stopCh)
	re.cancel()

	re.eventBus.Stop()

	// Restore terminal state
	if re.terminal != nil {
		re.terminal.Writer().ShowCursor()
		re.terminal.DisableRawMode()
	}

	return nil
}

func (re *RenderEngine) Render(component Component) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	if !re.running {
		return fmt.Errorf("render engine is not running")
	}

	// Trigger rendering
	select {
	case re.renderCh <- struct{}{}:
	default:
		// Skip if render channel is full (too frequent requests)
	}

	return nil
}

// SetTerminal sets the terminal for rendering
func (re *RenderEngine) SetTerminal(terminal Terminal) {
	re.mu.Lock()
	defer re.mu.Unlock()

	re.terminal = terminal
}

// AddComponent adds a component to the render engine
func (re *RenderEngine) AddComponent(component Component) {
	re.mu.Lock()
	defer re.mu.Unlock()

	re.components = append(re.components, component)

	// Trigger render
	select {
	case re.renderCh <- struct{}{}:
	default:
	}

	return
}

// RemoveComponent removes a component from the render engine
func (re *RenderEngine) RemoveComponent(component Component) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	for i, comp := range re.components {
		if comp == component {
			re.components = append(re.components[:i], re.components[i+1:]...)
			re.stateManager.RemoveState(component)
			break
		}
	}

	// Trigger render
	select {
	case re.renderCh <- struct{}{}:
	default:
	}

	return nil
}

// renderLoop handles the main rendering loop
func (re *RenderEngine) renderLoop() {
	ticker := time.NewTicker(re.frameRate)
	defer ticker.Stop()

	for {
		select {
		case <-re.ctx.Done():
			return
		case <-re.stopCh:
			return
		case <-ticker.C:
			// Scheduled render
			re.performRender()
		case <-re.renderCh:
			// Immediate render
			re.performRender()
		}
	}
}

// performRender executes the actual rendering
func (re *RenderEngine) performRender() {
	re.mu.RLock()
	components := make([]Component, len(re.components))
	copy(components, re.components)
	// width, height := re.width, re.height // TODO: Use for clipping/scrolling
	re.mu.RUnlock()

	if len(components) == 0 {
		return
	}

	// Get buffer from pool
	buffer := re.bufferPool.Get()
	defer re.bufferPool.Put(buffer)

	// Clear current frame
	re.currentFrame = re.currentFrame[:0]

	// Render all components
	for _, component := range components {
		if component == nil {
			continue
		}

		state := re.stateManager.GetState(component)
		if !state.Visible {
			continue
		}

		// Render component
		content := component.Render(re.ctx)
		if content == "" {
			continue
		}

		// Split into lines
		lines := strings.Split(content, "\n")
		re.currentFrame = append(re.currentFrame, lines...)
	}

	// Check if update is needed
	if re.needsUpdate() {
		re.updateDisplay()
		re.lastFrame = make([]string, len(re.currentFrame))
		copy(re.lastFrame, re.currentFrame)
	}
}

// needsUpdate checks if display needs to be updated
func (re *RenderEngine) needsUpdate() bool {
	if len(re.lastFrame) != len(re.currentFrame) {
		return true
	}

	for i, line := range re.currentFrame {
		if i >= len(re.lastFrame) || re.lastFrame[i] != line {
			return true
		}
	}

	return false
}

// updateDisplay updates the terminal display
func (re *RenderEngine) updateDisplay() {
	if re.terminal == nil {
		return
	}

	writer := re.terminal.Writer()

	// Ensure output buffer is flushed
	if flusher, ok := writer.(interface{ Flush() error }); ok {
		flusher.Flush()
	}

	// Move cursor to start position
	writer.MoveCursor(0, 0)

	// Output new content
	for i, line := range re.currentFrame {
		if i > 0 {
			writer.WriteString("\n")
		}

		// Truncate overly long lines
		if len(line) > re.width {
			line = line[:re.width]
		}

		writer.WriteString(line)

		// Clear remaining part of line
		lineWidth := DisplayWidth(line)
		if lineWidth < re.width {
			writer.WriteString(strings.Repeat(" ", re.width-lineWidth))
		}
	}

	// Clear extra lines
	if len(re.lastFrame) > len(re.currentFrame) {
		extraLines := len(re.lastFrame) - len(re.currentFrame)
		for i := 0; i < extraLines; i++ {
			writer.WriteString("\n")
			writer.WriteString(strings.Repeat(" ", re.width))
		}
	}
}

// inputLoop handles input processing loop
func (re *RenderEngine) inputLoop() {
	if re.terminal == nil {
		return
	}

	reader := re.terminal.Reader()

	for {
		select {
		case <-re.ctx.Done():
			return
		case <-re.stopCh:
			return
		default:
			key, err := reader.ReadKey()
			if err != nil {
				// If read error, sleep briefly and retry
				time.Sleep(time.Millisecond * 10)
				continue
			}

			// Create key event
			event := Event{
				Type:      EventTypeKey,
				Key:       key,
				Timestamp: time.Now(),
			}

			// Pass directly to all components
			re.mu.RLock()
			components := make([]Component, len(re.components))
			copy(components, re.components)
			re.mu.RUnlock()

			for _, component := range components {
				if component != nil {
					// Handle events asynchronously to avoid blocking
					go func(comp Component, evt Event) {
						comp.HandleEvent(evt)
						// Trigger re-render
						select {
						case re.renderCh <- struct{}{}:
						default:
						}
					}(component, event)
				}
			}
		}
	}
}

// BufferPool provides a pool for reusing string buffers
type BufferPool struct {
	pool sync.Pool
}

// NewBufferPool creates a new buffer pool
func NewBufferPool() *BufferPool {
	return &BufferPool{
		pool: sync.Pool{
			New: func() interface{} {
				return make([]string, 0, 1000)
			},
		},
	}
}

// Get retrieves a buffer from the pool
func (bp *BufferPool) Get() []string {
	return bp.pool.Get().([]string)
}

// Put returns a buffer to the pool
func (bp *BufferPool) Put(buffer []string) {
	buffer = buffer[:0] // Reset length but keep capacity
	bp.pool.Put(buffer)
}

// DiffCache provides differential caching for rendering performance optimization
type DiffCache struct {
	cache map[string]string
	keys  []string
	mutex sync.RWMutex
	size  int
}

// NewDiffCache creates a new differential cache
func NewDiffCache(maxSize int) *DiffCache {
	return &DiffCache{
		cache: make(map[string]string),
		keys:  make([]string, 0, maxSize),
		size:  maxSize,
	}
}

// Get retrieves a cached value
func (dc *DiffCache) Get(key string) (string, bool) {
	dc.mutex.RLock()
	defer dc.mutex.RUnlock()

	value, exists := dc.cache[key]
	return value, exists
}

// Set stores a value in cache
func (dc *DiffCache) Set(key, value string) {
	dc.mutex.Lock()
	defer dc.mutex.Unlock()

	// If exists, update value
	if _, exists := dc.cache[key]; exists {
		dc.cache[key] = value
		return
	}

	// If cache is full, remove oldest entry
	if len(dc.keys) >= dc.size {
		oldKey := dc.keys[0]
		delete(dc.cache, oldKey)
		dc.keys = dc.keys[1:]
	}

	// Add new entry
	dc.cache[key] = value
	dc.keys = append(dc.keys, key)
}

// Clear empties the cache
func (dc *DiffCache) Clear() {
	dc.mutex.Lock()
	defer dc.mutex.Unlock()

	dc.cache = make(map[string]string)
	dc.keys = dc.keys[:0]
}

// ansiRegex is used to remove ANSI escape sequences
var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// DisplayWidth calculates the display width of a string (considering ANSI escape sequences and Unicode characters)
func DisplayWidth(s string) int {
	// Remove ANSI escape sequences
	clean := ansiRegex.ReplaceAllString(s, "")
	// Calculate Unicode character width
	return runewidth.StringWidth(clean)
}

// TruncateString truncates string to specified display width
func TruncateString(s string, maxWidth int) string {
	if DisplayWidth(s) <= maxWidth {
		return s
	}

	// Remove ANSI sequences for width calculation
	clean := ansiRegex.ReplaceAllString(s, "")
	runes := []rune(clean)

	width := 0
	for i, r := range runes {
		w := runewidth.RuneWidth(r)
		if width+w > maxWidth {
			return string(runes[:i])
		}
		width += w
	}

	return s
}

// PadString pads string to specified width
func PadString(s string, width int, padChar rune) string {
	currentWidth := DisplayWidth(s)
	if currentWidth >= width {
		return s
	}

	padding := width - currentWidth
	return s + strings.Repeat(string(padChar), padding)
}

// CenterString centers a string within specified width
func CenterString(s string, width int) string {
	currentWidth := DisplayWidth(s)
	if currentWidth >= width {
		return s
	}

	leftPadding := (width - currentWidth) / 2
	rightPadding := width - currentWidth - leftPadding

	return strings.Repeat(" ", leftPadding) + s + strings.Repeat(" ", rightPadding)
}

// WrapText wraps text to specified width
func WrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		wordWidth := DisplayWidth(word)
		currentLineWidth := DisplayWidth(currentLine.String())

		// If current line is empty, add word directly
		if currentLine.Len() == 0 {
			currentLine.WriteString(word)
		} else if currentLineWidth+1+wordWidth <= width {
			// If adding space and word doesn't exceed width, add to current line
			currentLine.WriteString(" " + word)
		} else {
			// Otherwise start new line
			lines = append(lines, currentLine.String())
			currentLine.Reset()
			currentLine.WriteString(word)
		}
	}

	// Add last line
	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return lines
}
