// MACS Interop Fixture: Three-Layer Agent Governance Demonstration
//
// Layer 1: Identity — Ed25519-signed Agent Cards (CARD-SIGN-001/002/003)
// Layer 2: Trace    — 3-hop W3C Trace Context propagation (a2aext/trace)
// Layer 3: Trust    — Decision receipts + behavioral trust degradation
//
// Demonstrates: card identity remains cryptographically valid
// even when behavioral trust degrades below probation threshold.
package main

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/kuangmi-bit/macs-interop-fixture/pkg/card"
	"github.com/kuangmi-bit/macs-interop-fixture/pkg/receipt"
	"github.com/kuangmi-bit/macs-interop-fixture/pkg/trace"
	"github.com/kuangmi-bit/macs-interop-fixture/pkg/trust"
)

func main() {
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("  MACS Interop Fixture — Three-Layer Agent Governance")
	fmt.Println("  Card Identity → Trace Chain → Decision Receipts")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println()

	// ═══════════════════════════════════════════════
	// Layer 1: Agent Card Identity
	// ═══════════════════════════════════════════════
	fmt.Println("── Layer 1: Agent Card Identity (CARD-SIGN) ──")

	// Generate identity keys for three agents
	kpA, _ := card.GenerateKeyPair()
	kpB, _ := card.GenerateKeyPair()
	kpC, _ := card.GenerateKeyPair()

	// Create signed Agent Cards
	cardA, sigA, _ := card.NewAgentCard("Orchestrator", "agent-orch-001", kpA)
	cardB, sigB, _ := card.NewAgentCard("ResearchAgent", "agent-research-002", kpB)
	cardC, sigC, _ := card.NewAgentCard("ToolAgent", "agent-tool-003", kpC)

	// Verify all cards (CARD-SIGN-002)
	okA, _ := card.VerifySignature(cardA, sigA, kpA.PublicKey)
	okB, _ := card.VerifySignature(cardB, sigB, kpB.PublicKey)
	okC, _ := card.VerifySignature(cardC, sigC, kpC.PublicKey)

	fmt.Printf("  Agent A (Orchestrator):  id=%s fp=%s sig=%v\n", cardA.Identity.AgentID, cardA.Identity.Fingerprint, okA)
	fmt.Printf("  Agent B (Research):      id=%s fp=%s sig=%v\n", cardB.Identity.AgentID, cardB.Identity.Fingerprint, okB)
	fmt.Printf("  Agent C (Tool):          id=%s fp=%s sig=%v\n", cardC.Identity.AgentID, cardC.Identity.Fingerprint, okC)

	if !okA || !okB || !okC {
		fmt.Println("  FAIL: Card signature verification failed")
		return
	}
	fmt.Println("  ✅ All Agent Cards signed and verified")
	fmt.Println()

	// ═══════════════════════════════════════════════
	// Layer 2: Trace Chain (3-hop)
	// ═══════════════════════════════════════════════
	fmt.Println("── Layer 2: Trace Propagation (a2aext/trace, 3-hop) ──")

	tc, chain, _ := trace.NewTraceContext("Orchestrator")
	fmt.Printf("  Hop 0: %s (root) span=%s traceparent=%s\n",
		chain.Hops[0].AgentName, chain.Hops[0].SpanID, tc.FormatTraceparent())

	// Hop 1: Orchestrator → Research Agent
	tc1, hop1, _ := tc.NextHop("ResearchAgent", "delegate_research")
	chain.Hops = append(chain.Hops, hop1)
	fmt.Printf("  Hop 1: %s → %s span=%s parent=%s\n",
		hop1.ParentID[:8], hop1.AgentName, hop1.SpanID[:8], hop1.ParentID[:8])

	// Hop 2: Research Agent calls Tool Agent
	tc2, hop2, _ := tc1.NextHop("ToolAgent", "call_tool_search")
	chain.Hops = append(chain.Hops, hop2)
	fmt.Printf("  Hop 2: %s → %s span=%s parent=%s\n",
		hop1.AgentName, hop2.AgentName, hop2.SpanID[:8], hop2.ParentID[:8])

	// Verify causal chain
	if err := chain.VerifyChain(); err != nil {
		fmt.Printf("  FAIL: Chain verification failed: %v\n", err)
		return
	}
	fmt.Printf("  ✅ Trace chain verified: %d hops, trace-id=%s\n", len(chain.Hops), chain.TraceID[:16]+"...")
	fmt.Println()

	// ═══════════════════════════════════════════════
	// Layer 3: Decision Receipts + Trust Degradation
	// ═══════════════════════════════════════════════
	fmt.Println("── Layer 3: Decision Receipts + Trust ──")

	// Initialize trust states for all agents
	tsA := trust.NewTrustState(cardA.Identity.AgentID, cardA.Identity.Fingerprint, trust.TrustSignals{
		ComplianceRate: 0.95, ResponseLatency: 200, DriftScore: 0.05,
		DisagreementRate: 0.02, UptimePercent: 99.9,
	})
	tsB := trust.NewTrustState(cardB.Identity.AgentID, cardB.Identity.Fingerprint, trust.TrustSignals{
		ComplianceRate: 0.88, ResponseLatency: 450, DriftScore: 0.12,
		DisagreementRate: 0.08, UptimePercent: 99.5,
	})
	tsC := trust.NewTrustState(cardC.Identity.AgentID, cardC.Identity.Fingerprint, trust.TrustSignals{
		ComplianceRate: 0.92, ResponseLatency: 150, DriftScore: 0.03,
		DisagreementRate: 0.01, UptimePercent: 99.99,
	})

	fmt.Printf("  Initial trust: A=%.3f(%s) B=%.3f(%s) C=%.3f(%s)\n",
		tsA.Score, tsA.Status, tsB.Score, tsB.Status, tsC.Score, tsC.Status)
	fmt.Println()

	// Simulate workflow: 3-hop delegation with decisions
	var receipts receipt.ReceiptChain

	// Hop 0: Orchestrator decides to delegate
	r0, _ := receipt.NewReceipt(cardA.Identity.AgentID, chain.TraceID, chain.Hops[0].SpanID,
		nil, "orchestrate", "allowed", "orchestrator initiates research task", float64(tsA.Score))
	receipts = append(receipts, *r0)
	fmt.Printf("  Receipt #%d: %s | action=%s decision=%s trust=%.3f\n",
		0, r0.ReceiptID[:8], r0.Action, r0.Decision, r0.TrustScore)

	// Hop 1: Research Agent accepts delegation
	r1, _ := receipt.NewReceipt(cardB.Identity.AgentID, chain.TraceID, chain.Hops[1].SpanID,
		r0, "delegate_research", "allowed", "research agent accepts task", float64(tsB.Score))
	receipts = append(receipts, *r1)
	fmt.Printf("  Receipt #%d: %s | action=%s decision=%s trust=%.3f\n",
		1, r1.ReceiptID[:8], r1.Action, r1.Decision, r1.TrustScore)

	// ⚠️ Degrade trust for Agent B (simulates behavioral issues)
	fmt.Println()
	fmt.Println("  ⚠️  SIMULATING TRUST DEGRADATION: Agent B shows drift + disagreement")
	probationB, _ := tsB.ApplyDegradation(0.56, "high disagreement rate (0.35) + drift spike (0.40)")
	_ = tc1 // suppress unused warning
	_ = tc2

	// Re-verify: Agent B's card is still valid!
	okBAfter, _ := card.VerifySignature(cardB, sigB, kpB.PublicKey)
	fmt.Printf("  Agent B card still valid: %v (identity intact despite trust degradation)\n", okBAfter)
	_ = probationB

	// Hop 2: Tool Agent receives request — but sees degraded trust
	r2Decision := "allowed"
	r2Reason := "tool agent executes search"
	if tsB.Score < trust.ProbationThreshold {
		r2Decision = "probation"
		r2Reason = fmt.Sprintf("upstream agent %s in probation (score=%.3f), executing with reduced scope",
			cardB.Identity.AgentID, tsB.Score)
	}
	r2, _ := receipt.NewReceipt(cardC.Identity.AgentID, chain.TraceID, chain.Hops[2].SpanID,
		r1, "call_tool_search", r2Decision, r2Reason, float64(tsC.Score))
	receipts = append(receipts, *r2)
	fmt.Printf("  Receipt #%d: %s | action=%s decision=%s trust=%.3f\n",
		2, r2.ReceiptID[:8], r2.Action, r2.Decision, r2.TrustScore)

	fmt.Println()

	// Verify receipt chain integrity
	if err := receipts.VerifyChain(); err != nil {
		fmt.Printf("  FAIL: Receipt chain verification failed: %v\n", err)
		return
	}
	fmt.Println("  ✅ Receipt chain verified: 3 receipts, causally linked")

	// ═══════════════════════════════════════════════
	// Final Assertions
	// ═══════════════════════════════════════════════
	fmt.Println()
	fmt.Println("── Final Assertions ──")

	allPassed := true

	// 1. Agent Card identity intact
	if !okA || !okB || !okBAfter || !okC {
		fmt.Println("  ❌ Card identity verification failed")
		allPassed = false
	} else {
		fmt.Println("  ✅ 1. All Agent Cards remain cryptographically valid")
	}

	// 2. Trace chain intact
	if err := chain.VerifyChain(); err != nil {
		fmt.Printf("  ❌ Trace chain broken: %v\n", err)
		allPassed = false
	} else {
		fmt.Printf("  ✅ 2. Trace chain intact: %d hops, trace-id preserved\n", len(chain.Hops))
	}

	// 3. Decision receipts causally linked
	if err := receipts.VerifyChain(); err != nil {
		fmt.Printf("  ❌ Receipt chain broken: %v\n", err)
		allPassed = false
	} else {
		fmt.Printf("  ✅ 3. Decision receipts causally linked: %d receipts\n", len(receipts))
	}

	// 4. Trust degradation does NOT invalidate card
	if tsB.Score < trust.ProbationThreshold {
		if okBAfter {
			fmt.Printf("  ✅ 4. Trust degraded (%.3f < %.2f) but card identity still valid\n",
				tsB.Score, trust.ProbationThreshold)
		} else {
			fmt.Println("  ❌ Card invalidated during trust degradation")
			allPassed = false
		}
	} else {
		fmt.Printf("  ⚠️ 4. Trust score (%.3f) above probation threshold (%.2f) — degradation insufficient\n",
			tsB.Score, trust.ProbationThreshold)
	}

	// 5. Probation triggers protocol-level response
	if r2.Decision == "probation" {
		fmt.Println("  ✅ 5. Probation triggered protocol response (reduced scope)")
	} else if tsB.Score < trust.ProbationThreshold {
		fmt.Println("  ❌ Probation should have been triggered but wasn't")
		allPassed = false
	} else {
		fmt.Println("  ⚠️  Trust above probation threshold — no response needed")
	}

	fmt.Println()
	if allPassed {
		fmt.Println("═══════════════════════════════════════════════════════")
		fmt.Println("  ALL ASSERTIONS PASSED ✓")
		fmt.Println("  Card ≠ Trust: identity intact, behavior degraded")
		fmt.Println("═══════════════════════════════════════════════════════")
	} else {
		fmt.Println("═══════════════════════════════════════════════════════")
		fmt.Println("  SOME ASSERTIONS FAILED ✗")
		fmt.Println("═══════════════════════════════════════════════════════")
	}

	// Print key material for verification
	fmt.Println()
	fmt.Println("── Key Material (for external verification) ──")
	fmt.Printf("  Card A pubkey:  %s\n", base64.RawURLEncoding.EncodeToString(kpA.PublicKey)[:32]+"...")
	fmt.Printf("  Card B pubkey:  %s\n", base64.RawURLEncoding.EncodeToString(kpB.PublicKey)[:32]+"...")
	fmt.Printf("  Card C pubkey:  %s\n", base64.RawURLEncoding.EncodeToString(kpC.PublicKey)[:32]+"...")
	fmt.Printf("  Trace ID:       %s\n", chain.TraceID)
	fmt.Printf("  Receipt chain:  %s → %s → %s\n",
		receipts[0].ReceiptID[:8], receipts[1].ReceiptID[:8], receipts[2].ReceiptID[:8])
	fmt.Printf("  Trust scores:   A=%.3f B=%.3f C=%.3f\n", tsA.Score, tsB.Score, tsC.Score)

	// Verify receipt_chain CSV-style for easy parsing
	fmt.Println()
	fmt.Println("── Receipt Chain (CSV) ──")
	fmt.Println("hop,agent_id,trace_id,receipt_id,action,decision,trust_score")
	for i, r := range receipts {
		fmt.Printf("%d,%s,%s,%s,%s,%s,%.3f\n",
			i, r.AgentID, r.TraceID[:16], r.ReceiptID[:8], r.Action, r.Decision, r.TrustScore)
	}

	// Ensure separator is printed
	_ = strings.Repeat("=", 55)
}
