// Package receipt implements MACS §3.6 decision receipts:
// append-only chain of governance decisions keyed to agent_id + trace_id.
package receipt

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// DecisionReceipt records a governance decision for one action in a trace.
type DecisionReceipt struct {
	ReceiptID       string    `json:"receipt_id"`       // SHA-256 of canonical receipt
	AgentID         string    `json:"agent_id"`         // from Agent Card
	TraceID         string    `json:"trace_id"`         // from W3C trace context
	SpanID          string    `json:"span_id"`          // hop-specific span
	ParentReceiptID string    `json:"parent_receipt_id"` // previous receipt in chain (empty for root)
	Action          string    `json:"action"`           // "delegate", "call_tool", "return_result"
	Decision        string    `json:"decision"`         // "allowed", "probation", "blocked"
	Reason          string    `json:"reason"`
	TrustScore      float64   `json:"trust_score"` // 0.0-1.0 at time of decision
	IssuedAt        time.Time `json:"issued_at"`
	CanonicalHash   string    `json:"canonical_hash"`
}

// ReceiptChain is an append-only chain of decision receipts.
type ReceiptChain []DecisionReceipt

// NewReceipt creates a decision receipt and links it to the parent chain.
func NewReceipt(agentID, traceID, spanID string, parent *DecisionReceipt, action, decision, reason string, trustScore float64) (*DecisionReceipt, error) {
	parentID := ""
	if parent != nil {
		parentID = parent.ReceiptID
	}

	r := &DecisionReceipt{
		AgentID:         agentID,
		TraceID:         traceID,
		SpanID:          spanID,
		ParentReceiptID: parentID,
		Action:          action,
		Decision:        decision,
		Reason:          reason,
		TrustScore:      trustScore,
		IssuedAt:        time.Now().UTC(),
	}

	// Compute content-addressed receipt ID
	hash, err := r.computeHash()
	if err != nil {
		return nil, err
	}
	r.ReceiptID = hash[:16]
	r.CanonicalHash = hash

	return r, nil
}

func (r *DecisionReceipt) computeHash() (string, error) {
	canonical, err := json.Marshal(struct {
		AgentID         string  `json:"agent_id"`
		TraceID         string  `json:"trace_id"`
		SpanID          string  `json:"span_id"`
		ParentReceiptID string  `json:"parent_receipt_id"`
		Action          string  `json:"action"`
		Decision        string  `json:"decision"`
		Reason          string  `json:"reason"`
		TrustScore      float64 `json:"trust_score"`
	}{
		AgentID:         r.AgentID,
		TraceID:         r.TraceID,
		SpanID:          r.SpanID,
		ParentReceiptID: r.ParentReceiptID,
		Action:          r.Action,
		Decision:        r.Decision,
		Reason:          r.Reason,
		TrustScore:      r.TrustScore,
	})
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(canonical)
	return hex.EncodeToString(h[:]), nil
}

// VerifyChain checks that all receipts in a chain are causally linked.
func (chain ReceiptChain) VerifyChain() error {
	for i := 1; i < len(chain); i++ {
		if chain[i].ParentReceiptID != chain[i-1].ReceiptID {
			return fmt.Errorf("receipt %d parent %s != receipt %d id %s",
				i, chain[i].ParentReceiptID, i-1, chain[i-1].ReceiptID)
		}
		// Verify content-addressed ID
		h, err := chain[i].computeHash()
		if err != nil {
			return err
		}
		if chain[i].CanonicalHash != h {
			return fmt.Errorf("receipt %d: canonical hash mismatch", i)
		}
	}
	return nil
}
