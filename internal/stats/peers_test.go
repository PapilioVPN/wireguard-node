package stats

import (
	"net"
	"slices"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestPeerLedgerSamplesTrafficAndActivity(t *testing.T) {
	now := time.Unix(1_000, 0)
	a, b := wgtypes.Key{1}, wgtypes.Key{2}
	owners := map[wgtypes.Key]string{a: "a", b: "b"}
	owner := func(key wgtypes.Key) string { return owners[key] }
	fixture := []wgtypes.Peer{
		{PublicKey: a, LastHandshakeTime: now.Add(-time.Minute), TransmitBytes: 120, ReceiveBytes: 80,
			Endpoint: &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 31820}},
		{PublicKey: b, LastHandshakeTime: now, TransmitBytes: 50, ReceiveBytes: 30},
		{PublicKey: wgtypes.Key{3}, LastHandshakeTime: now, TransmitBytes: 100},
	}
	var ledger PeerLedger
	ledger.Observe(now, fixture, owner)
	checkUsage(t, ledger.One("a", a, true), PeerUsage{ID: "a", PublicKey: a.String(), Traffic: Traffic{120, 80}})
	checkUsage(t, allUsage(t, &ledger, owner, false), PeerUsage{ID: "b", PublicKey: b.String(), Traffic: Traffic{50, 30}})
	got := ledger.Activity(now, "a", a)
	if !got.Online || got.EndpointIP != "192.0.2.1" || got.LastActiveUnix != now.Unix() || got.LastHandshakeUnix != fixture[0].LastHandshakeTime.Unix() {
		t.Fatalf("initial activity = %+v", got)
	}
	later := now.Add(peerOnlineWindow + time.Second)
	ledger.Observe(later, fixture, owner)
	if got := ledger.Activity(later, "a", a); got.Online || got.EndpointIP != "192.0.2.1" || got.LastActiveUnix != now.Unix() {
		t.Fatalf("unchanged counters must age out online but retain the endpoint: %+v", got)
	}
	fixture[0].ReceiveBytes += 20
	ledger.Observe(later, fixture, owner)
	if got := ledger.Activity(later, "a", a); !got.Online || got.LastActiveUnix != later.Unix() || got.LastHandshakeUnix != fixture[0].LastHandshakeTime.Unix() {
		t.Fatalf("new traffic with the same old handshake must be visible: %+v", got)
	}
	checkUsage(t, ledger.One("a", a, false), PeerUsage{ID: "a", PublicKey: a.String(), Traffic: Traffic{0, 20}})
}

func TestPeerLedgerRetiresAndTransfersWithoutDoubleCounting(t *testing.T) {
	now := time.Unix(1_000, 0)
	key := wgtypes.Key{1}
	owners := map[wgtypes.Key]string{key: "old"}
	owner := func(key wgtypes.Key) string { return owners[key] }
	p := []wgtypes.Peer{{PublicKey: key, LastHandshakeTime: now, TransmitBytes: 10, ReceiveBytes: 20}}
	var ledger PeerLedger
	ledger.Observe(now, p, owner)
	ledger.Retire(key, "new")
	owners[key] = "new"
	p[0].TransmitBytes += 4
	ledger.Observe(now, p, owner)
	checkUsage(t, allUsage(t, &ledger, owner, true),
		PeerUsage{ID: "new", PublicKey: key.String(), Traffic: Traffic{4, 0}},
		PeerUsage{ID: "old", PublicKey: key.String(), Traffic: Traffic{10, 20}, Retired: true})
	checkUsage(t, allUsage(t, &ledger, owner, false))

	p[0].ReceiveBytes += 5
	ledger.Observe(now, p, owner)
	ledger.Retire(key, "")
	delete(owners, key)
	checkUsage(t, allUsage(t, &ledger, owner, false), PeerUsage{ID: "new", PublicKey: key.String(), Traffic: Traffic{0, 5}, Retired: true})
	owners[key] = "new"
	p[0].TransmitBytes, p[0].ReceiveBytes = 1, 2
	ledger.Observe(now, p, owner)
	checkUsage(t, allUsage(t, &ledger, owner, false), PeerUsage{ID: "new", PublicKey: key.String(), Traffic: Traffic{1, 7}})
	checkUsage(t, ledger.One("new", key, true), PeerUsage{ID: "new", PublicKey: key.String(), Traffic: Traffic{1, 7}})
	checkUsage(t, allUsage(t, &ledger, owner, false))
}

func TestPeerLedgerPreservesPendingUsageAcrossNativeCounterReset(t *testing.T) {
	for _, knownRemoval := range []bool{false, true} {
		now := time.Unix(1_000, 0)
		key := wgtypes.Key{1}
		owner := func(wgtypes.Key) string { return "a" }
		p := []wgtypes.Peer{{PublicKey: key, LastHandshakeTime: now, TransmitBytes: 9, ReceiveBytes: 20}}
		var ledger PeerLedger
		ledger.Observe(now, p, owner)
		if knownRemoval {
			ledger.MarkAbsent(nil)
			if got := ledger.Activity(now, "a", key); got.Online {
				t.Fatalf("a removed peer cannot still be online: %+v", got)
			}
		}
		p[0].TransmitBytes, p[0].ReceiveBytes = 1, 3
		ledger.Observe(now, p, owner)
		checkUsage(t, ledger.One("a", key, false), PeerUsage{ID: "a", PublicKey: key.String(), Traffic: Traffic{10, 23}})
	}
}

func checkUsage(t *testing.T, got []PeerUsage, want ...PeerUsage) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("usage = %+v; want %+v", got, want)
	}
}

func allUsage(t *testing.T, ledger *PeerLedger, owner func(wgtypes.Key) string, reset bool) []PeerUsage {
	t.Helper()
	rows, err := ledger.All(owner, reset)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}
