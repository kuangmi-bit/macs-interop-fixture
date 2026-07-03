// Package trust implements MACS §3.2-3.3 behavioral trust scoring.
// Trust scores degrade independently of Agent Card validity.
// A valid card with degraded trust triggers probation, not invalidation.
package trust

import (
	"fmt"
	"math"
	"time"
)

// Score represents a trust score between 0.0 and 1.0.
type Score float64

const (
	MaxScore     Score = 1.0
	MinScore     Score = 0.0
	ProbationThreshold Score = 0.4 // Below this: auto-probation
)

// TrustSignals are the five signals that contribute to the trust score.
type TrustSignals struct {
	ComplianceRate   float64 // % of decisions that passed compliance checks
	ResponseLatency  float64 // normalized (lower is better, 1.0 = instant)
	DriftScore       float64 // how much output drifts from expected (lower is better)
	DisagreementRate float64 // % of cross-validation disagreements
	UptimePercent    float64 // % uptime
}

// ScoreWeights define how much each signal contributes to the final score.
var ScoreWeights = map[string]float64{
	"compliance":     0.30,
	"latency":        0.15,
	"drift":          0.20,
	"disagreement":   0.25,
	"uptime":         0.10,
}

// CalculateScore computes the weighted trust score from signals.
func CalculateScore(s TrustSignals) Score {
	raw := 0.0
	raw += s.ComplianceRate * ScoreWeights["compliance"]
	raw += (1.0 - normalizeLatency(s.ResponseLatency)) * ScoreWeights["latency"]
	raw += (1.0 - s.DriftScore) * ScoreWeights["drift"]
	raw += (1.0 - s.DisagreementRate) * ScoreWeights["disagreement"]
	raw += (s.UptimePercent / 100.0) * ScoreWeights["uptime"]

	return Score(math.Round(raw*1000) / 1000)
}

// Status returns the trust status for a given score.
func (s Score) Status() string {
	switch {
	case s >= 0.8:
		return "healthy"
	case s >= 0.6:
		return "degrading"
	case s >= ProbationThreshold:
		return "warning"
	default:
		return "probation"
	}
}

// Degrade simulates behavioral trust degradation without touching Agent Card identity.
// This is the key property: card identity remains valid, trust can degrade independently.
func Degrade(current Score, degradationFactor float64) Score {
	newScore := Score(float64(current) * (1.0 - degradationFactor))
	if newScore < MinScore {
		return MinScore
	}
	return Score(math.Round(float64(newScore)*1000) / 1000)
}

// AgentTrustState binds an agent"s trust state to its Agent Card identity.
type AgentTrustState struct {
	AgentID     string       `json:"agent_id"`
	CardFingerprint string   `json:"card_fingerprint"` // Link to card identity
	Score       Score        `json:"score"`
	Status      string       `json:"status"`
	Signals     TrustSignals `json:"signals"`
	LastUpdated time.Time    `json:"last_updated"`
	Since       time.Time    `json:"since"`
}

// NewTrustState creates an initial trust state for an agent.
func NewTrustState(agentID, cardFP string, signals TrustSignals) *AgentTrustState {
	score := CalculateScore(signals)
	return &AgentTrustState{
		AgentID:         agentID,
		CardFingerprint: cardFP,
		Score:           score,
		Status:          score.Status(),
		Signals:         signals,
		LastUpdated:     time.Now().UTC(),
		Since:           time.Now().UTC(),
	}
}

// ApplyDegradation applies a degradation event and returns whether probation was triggered.
func (ts *AgentTrustState) ApplyDegradation(factor float64, reason string) (bool, error) {
	oldScore := ts.Score
	ts.Score = Degrade(ts.Score, factor)
	ts.Status = ts.Score.Status()
	ts.LastUpdated = time.Now().UTC()

	probationTriggered := oldScore >= ProbationThreshold && ts.Score < ProbationThreshold

	fmt.Printf("  [TRUST] agent=%s score %.3f→%.3f status:%s (reason: %s)\n",
		ts.AgentID, oldScore, ts.Score, ts.Status, reason)

	if probationTriggered {
		fmt.Printf("  ⚠️  PROBATION TRIGGERED: agent=%s crossed threshold %.2f\n", ts.AgentID, ProbationThreshold)
	}

	return probationTriggered, nil
}

func normalizeLatency(ms float64) float64 {
	// Normalize: 0ms → 1.0, 5000ms → 0.0
	return math.Max(0.0, math.Min(1.0, ms/5000.0))
}
