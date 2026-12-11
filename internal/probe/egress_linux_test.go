package probe

import (
	"testing"
	"time"
)

func TestNewRequiresAnExplicitValidTarget(t *testing.T) {
	if p, err := New("", "", time.Second); err != nil || p != nil {
		t.Fatalf("no target must keep the probe disabled: %+v, %v", p, err)
	}
	for _, v := range []struct {
		url, device string
		timeout     time.Duration
	}{
		{"", "eth0", time.Second}, {"https://", "", time.Second},
		{"ftp://example.test/", "", time.Second}, {"http://user@example.test", "", time.Second},
		{"https://example.test#fragment", "", time.Second}, {"http://example.test/", "invalid/device", time.Second},
		{"http://example.test/", "", 0},
	} {
		if p, err := New(v.url, v.device, v.timeout); err == nil || p != nil {
			t.Errorf("unexpectedly accepted %+v: %+v, %v", v, p, err)
		}
	}
	if p, err := New("https://example.test/probe?q=1", "eth0", time.Second); err != nil || p == nil {
		t.Fatalf("valid target rejected: %v", err)
	}
}
