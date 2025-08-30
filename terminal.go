package coal

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/eiannone/keyboard"
	"golang.org/x/term"
)

// ConsoleTerminal console terminal implementation
type ConsoleTerminal struct {
	mu             sync.RWMutex
	originalState  *term.State
	rawModeEnabled bool
	keyReader      *ConsoleReader
	writer         *ConsoleWriter
	width          int
	height         int
	closed         bool
	cleanup        func()
}

// NewTerminal creates a new terminal instance
func NewTerminal() (Terminal, error) {
	// Check if running in TTY environment
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("not running in a terminal environment - please run in a real terminal")
	}

	// Save original terminal state
	fd := int(os.Stdin.Fd())
	originalState, err := term.GetState(fd)
	if err != nil {
		return nil, fmt.Errorf("failed to get terminal state: %w", err)
	}

	// Get terminal size
	width, height, err := term.GetSize(fd)
	if err != nil {
		// Use default values if unable to get size
		width, height = 80, 24
	}

	terminal := &ConsoleTerminal{
		originalState: originalState,
		keyReader:     NewConsoleReader(),
		writer:        NewConsoleWriter(),
		width:         width,
		height:        height,
	}

	// Setup signal handling
	terminal.setupSignalHandling()

	return terminal, nil
}

// Reader returns the input reader
func (ct *ConsoleTerminal) Reader() Reader {
	return ct.keyReader
}

// Writer returns the output writer
func (ct *ConsoleTerminal) Writer() Writer {
	return ct.writer
}

// Size gets terminal size
func (ct *ConsoleTerminal) Size() (width, height int, err error) {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	if ct.closed {
		return 0, 0, errors.New("terminal is closed")
	}

	// Get terminal size in real time
	fd := int(os.Stdin.Fd())
	w, h, err := term.GetSize(fd)
	if err != nil {
		return ct.width, ct.height, nil // Return cached values
	}

	ct.width, ct.height = w, h
	return w, h, nil
}

// EnableRawMode enables raw mode
func (ct *ConsoleTerminal) EnableRawMode() error {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if ct.closed {
		return errors.New("terminal is closed")
	}

	if ct.rawModeEnabled {
		return nil // Already in raw mode
	}

	if err := keyboard.Open(); err != nil {
		return fmt.Errorf("failed to open keyboard: %w", err)
	}

	ct.rawModeEnabled = true
	return nil
}

// DisableRawMode disables raw mode
func (ct *ConsoleTerminal) DisableRawMode() error {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if ct.closed {
		return errors.New("terminal is closed")
	}

	if !ct.rawModeEnabled {
		return nil // Already not in raw mode
	}

	if err := keyboard.Close(); err != nil {
		return fmt.Errorf("failed to close keyboard: %w", err)
	}

	ct.rawModeEnabled = false
	return nil
}

// Close closes the terminal
func (ct *ConsoleTerminal) Close() error {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if ct.closed {
		return nil
	}

	if ct.originalState != nil {
		fd := int(os.Stdin.Fd())
		term.Restore(fd, ct.originalState)
	}

	if ct.rawModeEnabled {
		keyboard.Close()
	}

	if ct.cleanup != nil {
		ct.cleanup()
	}

	ct.closed = true
	return nil
}

// setupSignalHandling sets up signal handling
func (ct *ConsoleTerminal) setupSignalHandling() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH)

	go func() {
		for sig := range sigChan {
			switch sig {
			case syscall.SIGINT, syscall.SIGTERM:
				ct.Close()
				os.Exit(0)
			case syscall.SIGWINCH:
				// Window size change signal
				ct.handleResize()
			}
		}
	}()
}

// handleResize handles window size changes
func (ct *ConsoleTerminal) handleResize() {
	width, height, err := ct.Size()
	if err == nil {
		ct.mu.Lock()
		ct.width, ct.height = width, height
		ct.mu.Unlock()
	}
}

// ConsoleReader console reader
type ConsoleReader struct {
	nonBlocking bool
}

// NewConsoleReader creates a console reader
func NewConsoleReader() *ConsoleReader {
	return &ConsoleReader{}
}

// Read reads byte data
func (cr *ConsoleReader) Read(p []byte) (n int, err error) {
	return os.Stdin.Read(p)
}

// ReadKey reads key events
func (cr *ConsoleReader) ReadKey() (Key, error) {
	r, keyboardKey, err := keyboard.GetKey()
	if err != nil {
		return Key{}, err
	}

	key := Key{
		Rune: r,
	}

	// Map keyboard keys to our Key structure
	switch keyboardKey {
	case keyboard.KeyArrowUp:
		key.Name = "up"
	case keyboard.KeyArrowDown:
		key.Name = "down"
	case keyboard.KeyArrowLeft:
		key.Name = "left"
	case keyboard.KeyArrowRight:
		key.Name = "right"
	case keyboard.KeyEnter:
		key.Name = "enter"
	case keyboard.KeyEsc:
		key.Name = "escape"
	case keyboard.KeyBackspace, keyboard.KeyBackspace2:
		key.Name = "backspace"
	case keyboard.KeyDelete:
		key.Name = "delete"
	case keyboard.KeyTab:
		key.Name = "tab"
	case keyboard.KeySpace:
		key.Name = "space"
	case keyboard.KeyCtrlC:
		key.Name = "c"
		key.Ctrl = true
	case keyboard.KeyCtrlD:
		key.Name = "d"
		key.Ctrl = true
	default:
		if r != 0 {
			key.Name = string(r)
		}
	}

	return key, nil
}

// SetNonBlocking sets non-blocking mode
func (cr *ConsoleReader) SetNonBlocking(nonBlocking bool) error {
	cr.nonBlocking = nonBlocking
	return nil
}

// ConsoleWriter console writer
type ConsoleWriter struct {
	mu sync.Mutex
}

// NewConsoleWriter creates a console writer
func NewConsoleWriter() *ConsoleWriter {
	return &ConsoleWriter{}
}

// Write writes byte data
func (cw *ConsoleWriter) Write(p []byte) (n int, err error) {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	return os.Stdout.Write(p)
}

// WriteString writes string
func (cw *ConsoleWriter) WriteString(s string) (n int, err error) {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	return os.Stdout.WriteString(s)
}

// Clear clears the screen
func (cw *ConsoleWriter) Clear() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString("\033[2J\033[H")
	return err
}

// MoveCursor moves cursor to specified position
func (cw *ConsoleWriter) MoveCursor(x, y int) error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString(fmt.Sprintf("\033[%d;%dH", y+1, x+1))
	return err
}

// HideCursor hides the cursor
func (cw *ConsoleWriter) HideCursor() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString("\033[?25l")
	return err
}

// ShowCursor shows the cursor
func (cw *ConsoleWriter) ShowCursor() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString("\033[?25h")
	return err
}

// CursorUp moves cursor up
func (cw *ConsoleWriter) CursorUp(n int) error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString(fmt.Sprintf("\033[%dA", n))
	return err
}

// CursorDown moves cursor down
func (cw *ConsoleWriter) CursorDown(n int) error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString(fmt.Sprintf("\033[%dB", n))
	return err
}

// ClearLine clears current line
func (cw *ConsoleWriter) ClearLine() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString("\033[K")
	return err
}

// ClearFromCursor clears from cursor position to end of line
func (cw *ConsoleWriter) ClearFromCursor() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := os.Stdout.WriteString("\033[0K")
	return err
}

// MockTerminal mock terminal for testing
type MockTerminal struct {
	reader      *MockReader
	writer      *MockWriter
	width       int
	height      int
	rawMode     bool
	closed      bool
	keySequence []Key
	keyIndex    int
	output      []string
}

// NewMockTerminal creates a mock terminal
func NewMockTerminal() *MockTerminal {
	return &MockTerminal{
		reader: NewMockReader(),
		writer: NewMockWriter(),
		width:  80,
		height: 24,
	}
}

// Reader returns mock reader
func (mt *MockTerminal) Reader() Reader {
	return mt.reader
}

// Writer returns mock writer
func (mt *MockTerminal) Writer() Writer {
	return mt.writer
}

// Size returns terminal size
func (mt *MockTerminal) Size() (width, height int, err error) {
	if mt.closed {
		return 0, 0, errors.New("terminal is closed")
	}
	return mt.width, mt.height, nil
}

// EnableRawMode enables raw mode
func (mt *MockTerminal) EnableRawMode() error {
	if mt.closed {
		return errors.New("terminal is closed")
	}
	mt.rawMode = true
	return nil
}

// DisableRawMode disables raw mode
func (mt *MockTerminal) DisableRawMode() error {
	if mt.closed {
		return errors.New("terminal is closed")
	}
	mt.rawMode = false
	return nil
}

// Close closes the terminal
func (mt *MockTerminal) Close() error {
	mt.closed = true
	return nil
}

// SetKeySequence sets key sequence
func (mt *MockTerminal) SetKeySequence(keys []Key) {
	mt.keySequence = keys
	mt.keyIndex = 0
	mt.reader.SetKeySequence(keys)
}

// GetOutput gets output content
func (mt *MockTerminal) GetOutput() []string {
	return mt.writer.GetOutput()
}

// MockReader mock reader
type MockReader struct {
	keySequence []Key
	keyIndex    int
}

// NewMockReader creates a mock reader
func NewMockReader() *MockReader {
	return &MockReader{}
}

// Read reads byte data
func (mr *MockReader) Read(p []byte) (n int, err error) {
	// Simple simulation
	if len(p) == 0 {
		return 0, nil
	}

	if mr.keyIndex < len(mr.keySequence) {
		key := mr.keySequence[mr.keyIndex]
		mr.keyIndex++

		if key.Rune != 0 {
			p[0] = byte(key.Rune)
			return 1, nil
		}
	}

	// Simulate EOF
	time.Sleep(time.Millisecond * 100)
	return 0, nil
}

// ReadKey reads key
func (mr *MockReader) ReadKey() (Key, error) {
	if mr.keyIndex < len(mr.keySequence) {
		key := mr.keySequence[mr.keyIndex]
		mr.keyIndex++
		return key, nil
	}

	time.Sleep(time.Millisecond * 100)
	return Key{}, errors.New("no more keys")
}

// SetNonBlocking sets non-blocking mode
func (mr *MockReader) SetNonBlocking(nonBlocking bool) error {
	return nil
}

// SetKeySequence sets key sequence
func (mr *MockReader) SetKeySequence(keys []Key) {
	mr.keySequence = keys
	mr.keyIndex = 0
}

// MockWriter mock writer
type MockWriter struct {
	output []string
	mu     sync.Mutex
}

// NewMockWriter creates a mock writer
func NewMockWriter() *MockWriter {
	return &MockWriter{}
}

// Write writes byte data
func (mw *MockWriter) Write(p []byte) (n int, err error) {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = append(mw.output, string(p))
	return len(p), nil
}

// WriteString writes string
func (mw *MockWriter) WriteString(s string) (n int, err error) {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = append(mw.output, s)
	return len(s), nil
}

// Clear clears screen
func (mw *MockWriter) Clear() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = append(mw.output, "\033[2J\033[H")
	return nil
}

// MoveCursor moves cursor
func (mw *MockWriter) MoveCursor(x, y int) error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = append(mw.output, fmt.Sprintf("\033[%d;%dH", y+1, x+1))
	return nil
}

// HideCursor hides cursor
func (mw *MockWriter) HideCursor() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = append(mw.output, "\033[?25l")
	return nil
}

// ShowCursor shows cursor
func (mw *MockWriter) ShowCursor() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = append(mw.output, "\033[?25h")
	return nil
}

// GetOutput gets all output
func (mw *MockWriter) GetOutput() []string {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	result := make([]string, len(mw.output))
	copy(result, mw.output)
	return result
}

// GetLastOutput gets last output
func (mw *MockWriter) GetLastOutput() string {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	if len(mw.output) == 0 {
		return ""
	}

	return mw.output[len(mw.output)-1]
}

// GetAllOutput gets all output combined as single string
func (mw *MockWriter) GetAllOutput() string {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	return strings.Join(mw.output, "")
}

// Reset resets output
func (mw *MockWriter) Reset() {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	mw.output = nil
}
