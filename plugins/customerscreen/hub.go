package customerscreen

import (
	"encoding/json"
	"sync"
)

// live is the latest a till sent: who is serving and its view (core's TillView JSON, passed through as is).
type live struct {
	Cashier string          `json:"cashier"`
	View    json.RawMessage `json:"view"`
}

// event is one server-sent event to a screen.
type event struct {
	name string // view | paid | look
	data []byte
}

// sub is one open screen stream: the screen and the till device it follows ("" = waiting to be paired).
type sub struct {
	screen int64
	device string
	ch     chan event
}

// hub keeps each till's latest view in memory only (CSC-5) and fans pushes out to the screens following it.
// A push never waits on a screen: a full queue drops its oldest event (CSC-4).
type hub struct {
	mu    sync.Mutex
	views map[string]live
	subs  map[string]map[*sub]struct{}
}

func newHub() *hub { return &hub{views: map[string]live{}, subs: map[string]map[*sub]struct{}{}} }

const queue = 8

func (h *hub) send(s *sub, e event) {
	for {
		select {
		case s.ch <- e:
			return
		default:
			select { // full: drop the oldest, try again
			case <-s.ch:
			default:
			}
		}
	}
}

// subscribe opens a stream for a screen; cur is the till's latest view (nil when it has none). done closes it.
func (h *hub) subscribe(screen int64, device string) (s *sub, cur *live, done func()) {
	s = &sub{screen: screen, device: device, ch: make(chan event, queue)}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[device] == nil {
		h.subs[device] = map[*sub]struct{}{}
	}
	h.subs[device][s] = struct{}{}
	if v, ok := h.views[device]; ok && device != "" {
		cur = &v
	}
	return s, cur, func() { h.drop(s) }
}

func (h *hub) drop(s *sub) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[s.device][s]; ok {
		delete(h.subs[s.device], s)
		close(s.ch)
	}
	if len(h.subs[s.device]) == 0 {
		delete(h.subs, s.device)
	}
}

func (h *hub) push(device string, l live) {
	b, _ := json.Marshal(l)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.views[device] = l
	for s := range h.subs[device] {
		h.send(s, event{"view", b})
	}
}

func (h *hub) paid(device string, data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs[device] {
		h.send(s, event{"paid", data})
	}
}

// look sends the shop's look to every open screen (a setting, a file or the design changed).
func (h *hub) look(data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ss := range h.subs {
		for s := range ss {
			h.send(s, event{"look", data})
		}
	}
}

// cut ends a screen's streams (unlinked, or just paired): it reconnects and finds what it follows now.
func (h *hub) cut(screen int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for dev, ss := range h.subs {
		for s := range ss {
			if s.screen == screen {
				delete(ss, s)
				close(s.ch)
			}
		}
		if len(ss) == 0 {
			delete(h.subs, dev)
		}
	}
}
