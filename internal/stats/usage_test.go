package stats

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestOversizedAggregateNeverConsumesPendingRows(t *testing.T) {
	const count = 4096
	l := PeerLedger{retired: make(map[peerIdentity]Traffic, count)}
	for i := range count {
		var key wgtypes.Key
		binary.BigEndian.PutUint32(key[:4], uint32(i)+1)
		id := fmt.Sprintf("%04d", i) + strings.Repeat("\x01", 316)
		l.retired[peerIdentity{id: id, key: key}] = Traffic{UplinkBytes: 123, DownlinkBytes: 456}
	}
	owner := func(wgtypes.Key) string { return "" }
	for _, reset := range []bool{false, true} {
		if rows, err := l.All(owner, reset); !errors.Is(err, ErrDrainRequired) || rows != nil || len(l.retired) != count {
			t.Fatalf("oversized aggregate reset=%v consumed or returned a partial result: %d rows, %d pending, %v", reset, len(rows), len(l.retired), err)
		}
	}
	var total int
	for {
		page := l.Drain(owner, MaxDrainSize)
		for _, r := range page.Rows {
			if !r.Retired || r.Traffic != (Traffic{UplinkBytes: 123, DownlinkBytes: 456}) {
				t.Fatalf("unexpected delivered usage: %+v", r)
			}
		}
		total += len(page.Rows)
		if data, err := json.Marshal(page); err != nil || len(data) >= 4<<20 {
			t.Fatalf("drain page exceeded the transport cap: %d bytes, %v", len(data), err)
		}
		if !page.More {
			break
		}
		if len(page.Rows) != MaxDrainSize {
			t.Fatalf("partial drain page while more data was available: got %d rows", len(page.Rows))
		}
	}
	if total != count || len(l.retired) != 0 {
		t.Fatalf("drain delivered %d of %d rows, leaving %d pending", total, count, len(l.retired))
	}
}

func TestDrainPrioritizesArchivedUsageAndMergesReturningIdentity(t *testing.T) {
	a, b := wgtypes.Key{1}, wgtypes.Key{2}
	l := PeerLedger{retired: map[peerIdentity]Traffic{{id: "a", key: a}: {UplinkBytes: 7}}, live: map[wgtypes.Key]peerSample{
		a: {owner: "a", pending: Traffic{DownlinkBytes: 3}}, b: {owner: "b", pending: Traffic{UplinkBytes: 9}},
	}}
	owner := func(key wgtypes.Key) string { return map[wgtypes.Key]string{a: "a", b: "b"}[key] }
	first := l.Drain(owner, 1)
	if !first.More || len(first.Rows) != 1 || first.Rows[0] != (PeerUsage{ID: "a", PublicKey: a.String(), Traffic: Traffic{7, 3}}) {
		t.Fatalf("archive and returning identity should be one first row: %+v", first)
	}
	second := l.Drain(owner, 1)
	if second.More || len(second.Rows) != 1 || second.Rows[0].ID != "b" || second.Rows[0].Traffic.UplinkBytes != 9 {
		t.Fatalf("live-only remainder was not consumed once: %+v", second)
	}
	if final := l.Drain(owner, 1); final.Rows == nil || len(final.Rows) != 0 || final.More {
		t.Fatalf("unexpected final drain: %+v", final)
	}
}
