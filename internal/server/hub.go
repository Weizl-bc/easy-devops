package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/protocol"
	"github.com/Weizl-bc/easy-devops/internal/runner"
	"github.com/gorilla/websocket"
)

type StreamEvent struct {
	Type        string `json:"type"` // log | node_status | pre_status | exec_status | done
	ExecutionID string `json:"execution_id"`
	NodeExecID  string `json:"node_exec_id,omitempty"`
	Target      string `json:"target,omitempty"` // "pre" or node_exec_id
	Stream      string `json:"stream,omitempty"` // stdout | stderr | system
	Data        string `json:"data,omitempty"`
	Status      string `json:"status,omitempty"`
	Shell       string `json:"shell,omitempty"`
	ExitCode    int    `json:"exit_code,omitempty"`
	ErrorMsg    string `json:"error_msg,omitempty"`
	DurationMs  int64  `json:"duration_ms,omitempty"`
	SuccessCnt  int    `json:"success_nodes,omitempty"`
	FailedCnt   int    `json:"failed_nodes,omitempty"`
	Timestamp   int64  `json:"timestamp"`
}

type wsSubscriber struct {
	ch chan StreamEvent
}

type pendingAgentTask struct {
	onOutput func(stream, text string)
	doneCh   chan runner.ExecResult
	once     sync.Once
}

func (t *pendingAgentTask) finish(res runner.ExecResult) {
	t.once.Do(func() {
		t.doneCh <- res
		close(t.doneCh)
	})
}

type AgentConn struct {
	nodeID  string
	conn    *websocket.Conn
	writeMu sync.Mutex
	tasksMu sync.Mutex
	tasks   map[string]*pendingAgentTask
}

func (a *AgentConn) send(msgType string, payload any) error {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	_ = a.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return a.conn.WriteJSON(protocol.Message{Type: msgType, Payload: payload})
}

func (a *AgentConn) closeAllTasks(reason string) {
	a.tasksMu.Lock()
	defer a.tasksMu.Unlock()
	for id, t := range a.tasks {
		t.finish(runner.ExecResult{ExitCode: -1, Error: reason})
		delete(a.tasks, id)
	}
}

type Hub struct {
	mu          sync.RWMutex
	agents      map[string]*AgentConn
	subsMu      sync.RWMutex
	subscribers map[string]map[*wsSubscriber]struct{}
}

func NewHub() *Hub {
	return &Hub{
		agents:      make(map[string]*AgentConn),
		subscribers: make(map[string]map[*wsSubscriber]struct{}),
	}
}

func (h *Hub) RegisterAgent(nodeID string, conn *websocket.Conn) *AgentConn {
	ac := &AgentConn{
		nodeID: nodeID,
		conn:   conn,
		tasks:  make(map[string]*pendingAgentTask),
	}
	h.mu.Lock()
	if old, ok := h.agents[nodeID]; ok {
		old.closeAllTasks("agent reconnected with new session")
		_ = old.conn.Close()
	}
	h.agents[nodeID] = ac
	h.mu.Unlock()
	return ac
}

func (h *Hub) UnregisterAgent(nodeID string, ac *AgentConn) {
	h.mu.Lock()
	if cur, ok := h.agents[nodeID]; ok && cur == ac {
		delete(h.agents, nodeID)
	}
	h.mu.Unlock()
	ac.closeAllTasks("agent disconnected")
}

func (h *Hub) IsNodeOnline(nodeID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.agents[nodeID]
	return ok
}

func (h *Hub) OnlineNodeIDs() map[string]bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make(map[string]bool, len(h.agents))
	for id := range h.agents {
		out[id] = true
	}
	return out
}

func (h *Hub) HandleAgentMessage(ac *AgentConn, msgType string, raw json.RawMessage) {
	switch msgType {
	case protocol.MsgExecOutput:
		var p protocol.ExecOutputPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return
		}
		ac.tasksMu.Lock()
		task := ac.tasks[p.NodeExecID]
		ac.tasksMu.Unlock()
		if task != nil && task.onOutput != nil {
			task.onOutput(p.Stream, p.Data)
		}
	case protocol.MsgExecDone:
		var p protocol.ExecDonePayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return
		}
		ac.tasksMu.Lock()
		task := ac.tasks[p.NodeExecID]
		delete(ac.tasks, p.NodeExecID)
		ac.tasksMu.Unlock()
		if task != nil {
			task.finish(runner.ExecResult{
				Shell:     p.Shell,
				ExitCode:  p.ExitCode,
				TimedOut:  p.TimedOut,
				Cancelled: p.Cancelled,
				Error:     p.Error,
			})
		}
	case protocol.MsgHeartbeat:
		_ = ac.send(protocol.MsgHeartbeat, protocol.HeartbeatPayload{Timestamp: time.Now().Unix()})
	}
}

func (h *Hub) DispatchToAgent(ctx context.Context, nodeID, executionID, nodeExecID string, req runner.ExecRequest, onOutput func(stream, text string)) runner.ExecResult {
	h.mu.RLock()
	ac := h.agents[nodeID]
	h.mu.RUnlock()
	if ac == nil {
		return runner.ExecResult{ExitCode: -1, Error: "agent node is offline"}
	}

	task := &pendingAgentTask{
		onOutput: onOutput,
		doneCh:   make(chan runner.ExecResult, 1),
	}
	ac.tasksMu.Lock()
	ac.tasks[nodeExecID] = task
	ac.tasksMu.Unlock()

	err := ac.send(protocol.MsgExecStart, protocol.ExecStartPayload{
		NodeExecID:  nodeExecID,
		ExecutionID: executionID,
		Shell:       req.Shell,
		Script:      req.Script,
		WorkDir:     req.WorkDir,
		Env:         req.Env,
		TimeoutSec:  req.TimeoutSec,
		Detached:    req.Detached,
	})
	if err != nil {
		ac.tasksMu.Lock()
		delete(ac.tasks, nodeExecID)
		ac.tasksMu.Unlock()
		return runner.ExecResult{ExitCode: -1, Error: fmt.Sprintf("send exec_start failed: %v", err)}
	}

	select {
	case res := <-task.doneCh:
		return res
	case <-ctx.Done():
		_ = ac.send(protocol.MsgExecCancel, protocol.ExecCancelPayload{NodeExecID: nodeExecID})
		// Give agent a short window to report cancelled state cleanly.
		select {
		case res := <-task.doneCh:
			if !res.Cancelled && !res.TimedOut {
				res.Cancelled = true
			}
			return res
		case <-time.After(3 * time.Second):
			ac.tasksMu.Lock()
			delete(ac.tasks, nodeExecID)
			ac.tasksMu.Unlock()
			return runner.ExecResult{Cancelled: true, ExitCode: -1, Error: "execution cancelled"}
		}
	}
}

func (h *Hub) SubscribeExecution(execID string) (<-chan StreamEvent, func()) {
	sub := &wsSubscriber{ch: make(chan StreamEvent, 256)}
	h.subsMu.Lock()
	if h.subscribers[execID] == nil {
		h.subscribers[execID] = make(map[*wsSubscriber]struct{})
	}
	h.subscribers[execID][sub] = struct{}{}
	h.subsMu.Unlock()

	unsub := func() {
		h.subsMu.Lock()
		if m := h.subscribers[execID]; m != nil {
			delete(m, sub)
			if len(m) == 0 {
				delete(h.subscribers, execID)
			}
		}
		h.subsMu.Unlock()
	}
	return sub.ch, unsub
}

func (h *Hub) BroadcastExecution(ev StreamEvent) {
	if ev.Timestamp == 0 {
		ev.Timestamp = time.Now().UnixMilli()
	}
	h.subsMu.RLock()
	subs := h.subscribers[ev.ExecutionID]
	list := make([]*wsSubscriber, 0, len(subs))
	for s := range subs {
		list = append(list, s)
	}
	h.subsMu.RUnlock()

	for _, s := range list {
		select {
		case s.ch <- ev:
		default:
			log.Printf("[hub] dropping stream event for slow subscriber exec=%s", ev.ExecutionID)
		}
	}
}

func (h *Hub) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, ac := range h.agents {
		ac.closeAllTasks("server shutting down")
		_ = ac.conn.Close()
		delete(h.agents, id)
	}
}
