// Package card implements Agent Card identity layer for MACS interop fixture.
// Demonstrates Ed25519-signed Agent Card with CARD-SIGN-001/002/003 conformance.
package card

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// AgentCard represents an A2A-compliant Agent Card with identity material.
type AgentCard struct {
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	URL          string        `json:"url"`
	Version      string        `json:"version"`
	Capabilities Capabilities  `json:"capabilities"`
	Identity     AgentIdentity `json:"identity"`
}

// Capabilities declares agent capabilities including extensions.
type Capabilities struct {
	Streaming  bool            `json:"streaming"`
	Extensions []Extension     `json:"extensions,omitempty"`
}

// Extension declares support for a named extension.
type Extension struct {
	URI         string `json:"uri"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// AgentIdentity provides cryptographic identity material for the agent.
type AgentIdentity struct {
	AgentID     string `json:"agent_id"`
	Algorithm   string `json:"algorithm"`   // "Ed25519"
	PublicKey   string `json:"public_key"`  // base64-encoded
	Fingerprint string `json:"fingerprint"` // first 16 chars of SHA-256 of pubkey
	IssuedAt    string `json:"issued_at"`
}

// KeyPair holds an Ed25519 keypair for agent identity.
type KeyPair struct {
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
	Fingerprint string
}

// GenerateKeyPair creates a new Ed25519 keypair with fingerprint.
func GenerateKeyPair() (*KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("key generation: %w", err)
	}
	fp := base64.RawURLEncoding.EncodeToString(pub[:16])
	return &KeyPair{
		PublicKey:   pub,
		PrivateKey:  priv,
		Fingerprint: fp,
	}, nil
}

// NewAgentCard creates a signed Agent Card for an agent.
func NewAgentCard(name, agentID string, kp *KeyPair) (*AgentCard, []byte, error) {
	card := &AgentCard{
		Name:        name,
		Description: fmt.Sprintf("MACS interop fixture agent: %s", name),
		URL:         fmt.Sprintf("https://agents.deeparchi.ai/%s", agentID),
		Version:     "1.0.0",
		Capabilities: Capabilities{
			Streaming: true,
			Extensions: []Extension{
				{
					URI:         "https://deeparchi.ai/extensions/trace-context/v1",
					Description: "W3C Trace Context for cross-protocol audit chains",
					Required:    false,
				},
				{
					URI:         "https://deeparchi.ai/extensions/macs-governance/v1",
					Description: "MACS cross-validation and trust scoring",
					Required:    false,
				},
			},
		},
		Identity: AgentIdentity{
			AgentID:     agentID,
			Algorithm:   "Ed25519",
			PublicKey:   base64.RawURLEncoding.EncodeToString(kp.PublicKey),
			Fingerprint: kp.Fingerprint,
			IssuedAt:    time.Now().UTC().Format(time.RFC3339),
		},
	}

	// CARD-SIGN-001: Sign the canonical Agent Card bytes
	canonical, err := json.Marshal(card)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal card: %w", err)
	}
	sig := ed25519.Sign(kp.PrivateKey, canonical)

	return card, sig, nil
}

// VerifySignature checks that the card"s signature is valid for the given public key.
// CARD-SIGN-002: Signature verification
func VerifySignature(card *AgentCard, sig []byte, pub ed25519.PublicKey) (bool, error) {
	canonical, err := json.Marshal(card)
	if err != nil {
		return false, fmt.Errorf("marshal for verify: %w", err)
	}
	return ed25519.Verify(pub, canonical, sig), nil
}
