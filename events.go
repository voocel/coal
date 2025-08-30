package coal

import (
	"context"
	"sync"
	"time"
)

// EventBus represents an event bus
type EventBus struct {
	mu       sync.RWMutex
	handlers map[EventType][]EventHandler
	bufferCh chan Event
	stopCh   chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewEventBus creates a new event bus
func NewEventBus(bufferSize int) *EventBus {
	ctx, cancel := context.WithCancel(context.Background())

	return &EventBus{
		handlers: make(map[EventType][]EventHandler),
		bufferCh: make(chan Event, bufferSize),
		stopCh:   make(chan struct{}),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Subscribe subscribes to events
func (eb *EventBus) Subscribe(eventType EventType, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}

// Unsubscribe unsubscribes from events (removes all handlers of this type)
func (eb *EventBus) Unsubscribe(eventType EventType) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	delete(eb.handlers, eventType)
}

// Publish publishes an event (non-blocking)
func (eb *EventBus) Publish(event Event) bool {
	select {
	case eb.bufferCh <- event:
		return true
	case <-eb.ctx.Done():
		return false
	default:
		return false // Buffer full
	}
}

// PublishBlocking publishes an event (blocking)
func (eb *EventBus) PublishBlocking(event Event) error {
	select {
	case eb.bufferCh <- event:
		return nil
	case <-eb.ctx.Done():
		return eb.ctx.Err()
	}
}

// Start starts the event processing loop
func (eb *EventBus) Start() {
	go eb.processEvents()
}

// Stop stops the event bus
func (eb *EventBus) Stop() {
	eb.cancel()
	close(eb.stopCh)
}

// processEvents is the main event processing loop
func (eb *EventBus) processEvents() {
	for {
		select {
		case event := <-eb.bufferCh:
			eb.handleEvent(event)
		case <-eb.ctx.Done():
			return
		case <-eb.stopCh:
			return
		}
	}
}

// handleEvent handles a single event
func (eb *EventBus) handleEvent(event Event) {
	eb.mu.RLock()
	handlers := make([]EventHandler, len(eb.handlers[event.Type]))
	copy(handlers, eb.handlers[event.Type])
	eb.mu.RUnlock()

	for _, handler := range handlers {
		func() {
			defer func() {
				if r := recover(); r != nil {
					// Handler panic doesn't affect other handlers
				}
			}()

			handler(event)
		}()
	}
}

// EventEmitter represents an event emitter
type EventEmitter struct {
	bus *EventBus
}

// NewEventEmitter creates an event emitter
func NewEventEmitter(bus *EventBus) *EventEmitter {
	return &EventEmitter{bus: bus}
}

// EmitKey emits a key event
func (ee *EventEmitter) EmitKey(key Key, source Component) {
	event := Event{
		Type:      EventTypeKey,
		Key:       key,
		Timestamp: time.Now(),
		Source:    source,
	}
	ee.bus.Publish(event)
}

// EmitResize emits a window resize event
func (ee *EventEmitter) EmitResize(width, height int, source Component) {
	event := Event{
		Type: EventTypeResize,
		Data: map[string]int{
			"width":  width,
			"height": height,
		},
		Timestamp: time.Now(),
		Source:    source,
	}
	ee.bus.Publish(event)
}

// EmitMouse emits a mouse event
func (ee *EventEmitter) EmitMouse(data any, source Component) {
	event := Event{
		Type:      EventTypeMouse,
		Data:      data,
		Timestamp: time.Now(),
		Source:    source,
	}
	ee.bus.Publish(event)
}

// EmitTimer emits a timer event
func (ee *EventEmitter) EmitTimer(data any, source Component) {
	event := Event{
		Type:      EventTypeTimer,
		Data:      data,
		Timestamp: time.Now(),
		Source:    source,
	}
	ee.bus.Publish(event)
}

// EmitCustom emits a custom event
func (ee *EventEmitter) EmitCustom(data any, source Component) {
	event := Event{
		Type:      EventTypeCustom,
		Data:      data,
		Timestamp: time.Now(),
		Source:    source,
	}
	ee.bus.Publish(event)
}

// KeyEventManager manages key events
type KeyEventManager struct {
	emitter *EventEmitter
	keyMap  map[string]EventHandler
	mu      sync.RWMutex
}

// NewKeyEventManager creates a key event manager
func NewKeyEventManager(emitter *EventEmitter) *KeyEventManager {
	return &KeyEventManager{
		emitter: emitter,
		keyMap:  make(map[string]EventHandler),
	}
}

// BindKey binds a key handler
func (km *KeyEventManager) BindKey(keyName string, handler EventHandler) {
	km.mu.Lock()
	defer km.mu.Unlock()

	km.keyMap[keyName] = handler
}

// UnbindKey unbinds a key handler
func (km *KeyEventManager) UnbindKey(keyName string) {
	km.mu.Lock()
	defer km.mu.Unlock()

	delete(km.keyMap, keyName)
}

// HandleKeyEvent handles key events
func (km *KeyEventManager) HandleKeyEvent(event Event) error {
	if event.Type != EventTypeKey {
		return nil
	}

	km.mu.RLock()
	handler, exists := km.keyMap[event.Key.Name]
	km.mu.RUnlock()

	if exists {
		return handler(event)
	}

	return nil
}

// StateManager manages component state
type StateManager struct {
	mu     sync.RWMutex
	states map[Component]State
}

// NewStateManager creates a state manager
func NewStateManager() *StateManager {
	return &StateManager{
		states: make(map[Component]State),
	}
}

// GetState gets component state
func (sm *StateManager) GetState(component Component) State {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if state, exists := sm.states[component]; exists {
		return state
	}

	// Return default state
	return State{
		Type:    StateInitial,
		Visible: true,
	}
}

// SetState sets component state
func (sm *StateManager) SetState(component Component, state State) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.states[component] = state
}

// UpdateState updates component state
func (sm *StateManager) UpdateState(component Component, updateFunc func(State) State) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	currentState := sm.states[component]
	newState := updateFunc(currentState)
	sm.states[component] = newState
}

// RemoveState removes component state
func (sm *StateManager) RemoveState(component Component) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	delete(sm.states, component)
}

// ListStates lists all states
func (sm *StateManager) ListStates() map[Component]State {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make(map[Component]State)
	for comp, state := range sm.states {
		result[comp] = state
	}

	return result
}
