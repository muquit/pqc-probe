package probe

import "time"

// Verdict values.
const (
	VerdictPQ    = "pq"
	VerdictNoPQ  = "no_pq"
	VerdictError = "error"
)

// GroupResult is the outcome of one per-group handshake (-all mode).
type GroupResult struct {
	Group     string `json:"group"`
	PQ        bool   `json:"pq"`
	Supported bool   `json:"supported"`
	Error     string `json:"error,omitempty"`
}

// CertInfo describes one certificate in the chain the server presented.
type CertInfo struct {
	Subject string `json:"subject"`        // common name, or the closest substitute
	Key     string `json:"key"`            // public key type and size, e.g. "RSA 2048"
	Sent    bool   `json:"sent"`           // false for a root the client already had
	Root    bool   `json:"root,omitempty"` // self-signed trust anchor
}

// Result is the public API schema. Keep the JSON tags stable.
type Result struct {
	Domain      string        `json:"domain"`
	Port        string        `json:"port"`
	Verdict     string        `json:"verdict"`
	PQ          bool          `json:"pq"`
	KeyExchange string        `json:"key_exchange,omitempty"`
	TLSVersion  string        `json:"tls_version,omitempty"`
	CipherSuite string        `json:"cipher_suite,omitempty"`
	TookMS      int64         `json:"took_ms"`
	CertValid   *bool         `json:"cert_valid,omitempty"`
	CertError   string        `json:"cert_error,omitempty"`
	ServerKey   string        `json:"server_key,omitempty"`
	Chain       []CertInfo    `json:"chain,omitempty"`
	P256CAs     []string      `json:"ecdsa_p256_cas,omitempty"`
	Groups      []GroupResult `json:"groups,omitempty"`
	Note        string        `json:"note,omitempty"`
	Error       string        `json:"error,omitempty"`
	CheckedAt   time.Time     `json:"checked_at"`
	Cached      bool          `json:"cached"`
}
