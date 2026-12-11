package config

import (
	"errors"
	"net/netip"
	"testing"
)

func TestPrepareRouting(t *testing.T) {
	for _, input := range []*Routing{
		{EgressInterface: "wg0"}, {EgressInterface: "eth 1"},
		{Policy: &PolicyRoute{Table: 254, Priority: 100}},
		{Policy: &PolicyRoute{Table: 20100, Priority: 0}},
		{Policy: &PolicyRoute{Table: 20100, Priority: 32766}},
		{Policy: &PolicyRoute{Table: 20100, Priority: 100, Gateway: netip.MustParseAddr("2001:db8::1")}},
	} {
		if _, err := PrepareRouting(input, "wg0"); !errors.Is(err, ErrInvalid) {
			t.Errorf("invalid routing accepted: %+v: %v", input, err)
		}
	}
	in := &Routing{EgressInterface: "eth0", Masquerade: true, Policy: &PolicyRoute{Table: 20100, Priority: 800, Gateway: netip.MustParseAddr("198.51.100.1")}}
	out, err := PrepareRouting(in, "wg0")
	if err != nil || !in.Equal(out) {
		t.Fatalf("valid config did not round trip: %+v %v", out, err)
	}
	out.Policy.Table++
	if in.Equal(out) || (*Routing)(nil).Equal(out) {
		t.Fatal("normalized policy retained a mutable alias or ignored presence")
	}
}
