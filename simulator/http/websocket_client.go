package httpserver

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"load-balancer/internal/contract"
)

const (
	maxCommandBytes       = 64 * 1024
	writeWait             = 5 * time.Second
	pongWait              = 60 * time.Second
	pingPeriod            = 20 * time.Second
	criticalQueueCapacity = 8
)

type wsClient struct {
	critical        [][]byte
	latest          []byte
	inspectionFrame []byte
	conn            *websocket.Conn
	wake            chan struct{}
	done            chan struct{}

	inspectionGeneration uint64
	inspection           *contract.InspectionRequest
	closeOnce            sync.Once

	mu                sync.Mutex
	stopped           bool
	lastWasInspection bool
}

func newWSClient(conn *websocket.Conn) *wsClient {
	return &wsClient{
		conn: conn, critical: make([][]byte, 0, criticalQueueCapacity),
		wake: make(chan struct{}, 1), done: make(chan struct{}),
	}
}

func (c *wsClient) stopLocked() {
	if !c.stopped {
		c.stopped = true
		c.critical = nil
		c.latest = nil
		c.inspection = nil
		c.inspectionFrame = nil
		close(c.done)
	}
}

func (c *wsClient) closeConnection() {
	c.closeOnce.Do(func() {
		// Closing the connection also interrupts a blocked reader or writer.
		if c.conn != nil {
			c.conn.Close()
		}
	})
}

func (c *wsClient) stop() {
	c.mu.Lock()
	c.stopLocked()
	c.mu.Unlock()
	c.closeConnection()
}

func (c *wsClient) signalLocked() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Ordinary measurements share one replaceable slot behind critical frames.
func (c *wsClient) queueLatest(frame []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return
	}
	c.latest = frame
	c.signalLocked()
}

// Ends and private replies share one FIFO. An end discards older measurements.
// On overflow the caller closes the socket after releasing publication locks.
func (c *wsClient) queueCritical(frame []byte, barrier bool) (overflow bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return false
	}
	if len(c.critical) == criticalQueueCapacity {
		c.stopLocked()
		return true
	}
	if barrier {
		c.latest = nil
	}
	c.critical = append(c.critical, frame)
	c.signalLocked()
	return false
}

func (c *wsClient) closeOverflow() {
	c.closeConnection()
	log.Printf("WebSocket connection closed: critical frame queue full (capacity %d)", criticalQueueCapacity)
}

// The writer chooses critical frames and measurements under the same lock.
func (c *wsClient) takeFrame() ([]byte, bool) {
	frame, _, ok := c.takeQueuedFrame()
	return frame, ok
}

func (c *wsClient) takeQueuedFrame() ([]byte, uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return nil, 0, false
	}
	if len(c.critical) != 0 {
		frame := c.critical[0]
		copy(c.critical, c.critical[1:])
		c.critical[len(c.critical)-1] = nil
		c.critical = c.critical[:len(c.critical)-1]
		return frame, 0, true
	}
	// Alternate both streams when they are ready. Changing the selected item
	// does not reset the turn or starve aggregates on a slow connection.
	inspectionTurn := c.latest == nil || !c.lastWasInspection
	if c.inspectionFrame != nil && inspectionTurn {
		frame := c.inspectionFrame
		c.inspectionFrame = nil
		c.lastWasInspection = true
		return frame, c.inspectionGeneration, true
	}
	if c.latest != nil {
		frame := c.latest
		c.latest = nil
		c.lastWasInspection = false
		return frame, 0, true
	}
	return nil, 0, false
}

// Claim immediately before writing. A newer click cancels a response still here;
// once claimed, the frame may finish and its requestId guards the browser.
func (c *wsClient) claimFrame(generation uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.stopped && (generation == 0 || generation == c.inspectionGeneration)
}

func (c *wsClient) queueReply(message any) {
	frame, err := json.Marshal(message)
	if err != nil {
		log.Printf("WebSocket command reply serialization failed: %v", err)
		c.stop()
		return
	}
	if c.queueCritical(frame, false) {
		c.closeOverflow()
	}
}

func (c *wsClient) replyCommand(result contract.CommandResultFrame) {
	c.queueReply(result)
}

func (h *Hub) readCommands(c *wsClient) {
	defer h.unregisterClient(c)
	c.conn.SetReadLimit(maxCommandBytes)
	if err := c.conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		var envelope contract.Envelope
		if err := c.conn.ReadJSON(&envelope); err != nil {
			return
		}
		if envelope.Type == contract.SetInspection {
			h.readInspection(c, envelope.Payload)
			continue
		}
		if h.submit == nil {
			continue
		}
		if err := h.submit(envelope, c.replyCommand); err != nil {
			log.Printf("UI command %q rejected: %v", envelope.Type, err)
			if envelope.Type == contract.StopSimulation {
				c.replyCommand(contract.CommandResultFrame{
					Type:        "commandResult",
					CommandType: envelope.Type,
					RunID:       envelope.RunID,
					CommandID:   envelope.CommandID,
					Status:      contract.CommandRejected,
					Error:       err.Error(),
				})
				continue
			}
			c.queueReply(contract.CommandErrorFrame{
				Type: "commandError", CommandType: envelope.Type, Error: err.Error(),
			})
		}
	}
}

func (h *Hub) writeFrames(c *wsClient) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	defer c.stop()
	for {
		select {
		case <-h.done:
			return
		case <-c.done:
			return
		case <-ticker.C:
			if err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
				return
			}
		default:
		}
		if frame, generation, ok := c.takeQueuedFrame(); ok {
			if err := c.conn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
				return
			}
			if !c.claimFrame(generation) {
				continue
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, frame); err != nil {
				return
			}
			continue
		}
		select {
		case <-h.done:
			return
		case <-c.done:
			return
		case <-c.wake:
		case <-ticker.C:
			if err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
				return
			}
		}
	}
}
