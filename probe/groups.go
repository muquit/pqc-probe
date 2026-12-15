package probe

import "crypto/tls"

// Group is a TLS key exchange group the probe knows about.
type Group struct {
	Name string
	ID   tls.CurveID
	PQ   bool
}

// PQGroups are the hybrid ML-KEM groups (TLS 1.3 only).
var PQGroups = []Group{
	{Name: "X25519MLKEM768", ID: tls.X25519MLKEM768, PQ: true},
	{Name: "SecP256r1MLKEM768", ID: tls.SecP256r1MLKEM768, PQ: true},
	{Name: "SecP384r1MLKEM1024", ID: tls.SecP384r1MLKEM1024, PQ: true},
}

// ClassicalGroups are the non-PQ groups probed in -all mode.
var ClassicalGroups = []Group{
	{Name: "X25519", ID: tls.X25519, PQ: false},
	{Name: "P-256", ID: tls.CurveP256, PQ: false},
	{Name: "P-384", ID: tls.CurveP384, PQ: false},
	{Name: "P-521", ID: tls.CurveP521, PQ: false},
}

// AllGroups returns every group, PQ first.
func AllGroups() []Group {
	groups := append([]Group{}, PQGroups...)
	return append(groups, ClassicalGroups...)
}

// GroupName returns a readable name for a negotiated curve ID.
func GroupName(id tls.CurveID) string {
	for _, group := range AllGroups() {
		if group.ID == id {
			return group.Name
		}
	}
	return id.String()
}

// IsPQ reports whether id is a hybrid PQ group.
func IsPQ(id tls.CurveID) bool {
	for _, g := range PQGroups {
		if g.ID == id {
			return true
		}
	}
	return false
}

func curveIDs(groups []Group) []tls.CurveID {
	ids := make([]tls.CurveID, len(groups))
	for i, group := range groups {
		ids[i] = group.ID
	}
	return ids
}
