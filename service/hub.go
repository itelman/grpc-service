package service

import (
	"sync"
	"time"
)

// adminHub is the single point every RPC call is reported to, and the
// single point every connected admin client reads from. It lives as a field
// on myService (see service.go) rather than as a package-level variable, so
// a fresh instance is created for every StartMyMicroservice call.
type adminHub struct {
	mu            sync.Mutex
	nextID        int
	logListeners  map[int]chan *Event
	statListeners map[int]*statCounter
}

func newAdminHub() *adminHub {
	return &adminHub{
		logListeners:  make(map[int]chan *Event),
		statListeners: make(map[int]*statCounter),
	}
}

// record is called by the interceptors (service.go) for every allowed RPC,
// right before the actual handler runs. It is broadcast to whichever
// listeners are registered at that moment - in particular, the call that
// subscribes a brand-new Logging/Statistics listener is recorded to every
// *other* already-connected listener, but not to the listener it is about
// to create (that one is only added to the hub afterwards, inside the
// handler), which matches the ordering the handout's tests expect.
func (h *adminHub) record(evt *Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.logListeners {
		select {
		case ch <- evt:
		default:
			// A slow or stuck log subscriber must never block the RPC
			// that produced this event.
		}
	}
	for _, c := range h.statListeners {
		c.inc(evt.Method, evt.Consumer)
	}
}

func (h *adminHub) addLogListener() (int, chan *Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextID
	h.nextID++
	ch := make(chan *Event, 256)
	h.logListeners[id] = ch
	return id, ch
}

func (h *adminHub) removeLogListener(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.logListeners, id)
}

func (h *adminHub) addStatListener() (int, *statCounter) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextID
	h.nextID++
	c := newStatCounter()
	h.statListeners[id] = c
	return id, c
}

func (h *adminHub) removeStatListener(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.statListeners, id)
}

// statCounter is one Statistics subscriber's own running tally. It resets
// every time that subscriber's interval ticks and a snapshot is sent, which
// is why two subscribers with different intervals see different numbers.
type statCounter struct {
	mu         sync.Mutex
	byMethod   map[string]uint64
	byConsumer map[string]uint64
}

func newStatCounter() *statCounter {
	return &statCounter{
		byMethod:   make(map[string]uint64),
		byConsumer: make(map[string]uint64),
	}
}

func (c *statCounter) inc(method, consumer string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.byMethod[method]++
	c.byConsumer[consumer]++
}

func (c *statCounter) snapshotAndReset() *Stat {
	c.mu.Lock()
	defer c.mu.Unlock()
	snap := &Stat{
		Timestamp:  time.Now().Unix(),
		ByMethod:   c.byMethod,
		ByConsumer: c.byConsumer,
	}
	c.byMethod = make(map[string]uint64)
	c.byConsumer = make(map[string]uint64)
	return snap
}
