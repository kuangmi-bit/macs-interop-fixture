// Package trace implements W3C Trace Context propagation for multi-hop agent delegation.
// a2aext/trace core: trace-id preserved, span-id regenerated at each hop.
package trace

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// TraceContext carries W3C Trace Context across agent hops.
type TraceContext struct {
	TraceID    string `json:"trace_id"`    // 32-char hex, invariant across hops
	SpanID     string `json:"span_id"`     // 16-char hex, unique per hop
	ParentID   string `json:"parent_id"`   // previous span-id
	TraceFlags string `json:"trace_flags"` // "01" = sampled
	Tracestate string `json:"tracestate"`  // "deeparchi=br:1,..."
	HopCount   int    `json:"hop_count"`
}

// Hop represents one delegation step in the trace chain.
type Hop struct {
	AgentName string    `json:"agent_name"`
	Action    string    `json:"action"` // "send_message", "call_tool", "delegate"
	SpanID    string    `json:"span_id"`
	ParentID  string    `json:"parent_id"`
	Timestamp time.Time `json:"timestamp"`
}

// TraceChain is the complete causal chain of agent delegations.
type TraceChain struct {
	TraceID string `json:"trace_id"`
	Hops    []Hop  `json:"hops"`
	Root    string `json:"root_agent"` // the orchestrator
}

// NewTraceContext starts a new trace from an orchestrator agent.
func NewTraceContext(rootAgent string) (*TraceContext, *TraceChain, error) {
	traceID := genHex(32)
	rootSpanID := genHex(16)

	tc := &TraceContext{
		TraceID:    traceID,
		SpanID:     rootSpanID,
		ParentID:   "", // root has no parent
		TraceFlags: "01",
		Tracestate: "deeparchi=br:1",
		HopCount:   0,
	}

	chain := &TraceChain{
		TraceID: traceID,
		Hops: []Hop{
			{
				AgentName: rootAgent,
				Action:    "orchestrate",
				SpanID:    rootSpanID,
				ParentID:  "",
				Timestamp: time.Now().UTC(),
			},
		},
		Root: rootAgent,
	}

	return tc, chain, nil
}

// NextHop advances the trace to the next agent in the delegation chain.
// Returns the new TraceContext and appended Hop.
func (tc *TraceContext) NextHop(agentName, action string) (*TraceContext, Hop, error) {
	newSpanID := genHex(16)

	hop := Hop{
		AgentName: agentName,
		Action:    action,
		SpanID:    newSpanID,
		ParentID:  tc.SpanID,
		Timestamp: time.Now().UTC(),
	}

	next := &TraceContext{
		TraceID:    tc.TraceID,
		SpanID:     newSpanID,
		ParentID:   tc.SpanID,
		TraceFlags: tc.TraceFlags,
		Tracestate: appendTracestate(tc.Tracestate, fmt.Sprintf("hop=%d", tc.HopCount+1)),
		HopCount:   tc.HopCount + 1,
	}

	return next, hop, nil
}

// VerifyChain checks that a trace chain is causally consistent.
func (chain *TraceChain) VerifyChain() error {
	if len(chain.Hops) == 0 {
		return fmt.Errorf("empty chain")
	}
	if chain.Hops[0].ParentID != "" {
		return fmt.Errorf("root hop has parent_id (expected empty)")
	}
	for i := 1; i < len(chain.Hops); i++ {
		if chain.Hops[i].ParentID != chain.Hops[i-1].SpanID {
			return fmt.Errorf("hop %d parent_id %s != hop %d span_id %s",
				i, chain.Hops[i].ParentID, i-1, chain.Hops[i-1].SpanID)
		}
	}
	return nil
}

// FormatTraceparent returns the W3C traceparent header value.
func (tc *TraceContext) FormatTraceparent() string {
	return fmt.Sprintf("00-%s-%s-%s", tc.TraceID, tc.SpanID, tc.TraceFlags)
}

func genHex(length int) string {
	b := make([]byte, length/2)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func appendTracestate(existing, entry string) string {
	if existing == "" {
		return entry
	}
	if strings.Contains(existing, entry) {
		return existing
	}
	return existing + "," + entry
}
