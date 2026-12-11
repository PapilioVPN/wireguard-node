package lifecycle

import (
	"errors"
	"testing"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type samplingKernel struct {
	faultingKernel
	reads int
	err   error
}

func (k *samplingKernel) ObservePeers(execution.Link) ([]wgtypes.Peer, error) {
	k.reads++
	return k.current, k.err
}

func TestPeerSampleSharesNativeReadsAndErrors(t *testing.T) {
	k := new(samplingKernel)
	active := &managed{roster: peers.NewRoster(nil)}
	for range 3 {
		if err := refreshPeerSample(k, active, time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	if k.reads != 0 {
		t.Fatalf("empty roster took %d reads", k.reads)
	}
	key := wgtypes.Key{1}
	active.roster = peers.NewRoster([]config.ManagedPeer{{ID: "a", Key: key}})
	k.current = []wgtypes.Peer{{PublicKey: key, LastHandshakeTime: time.Now(), TransmitBytes: 10}}
	for range 10 {
		if err := refreshPeerSample(k, active, time.Minute); err != nil {
			t.Fatal(err)
		}
		if len(active.peerLedger.One("a", key, false)) != 1 || !active.peerLedger.Activity(time.Now(), "a", key).Online {
			t.Fatal("the same sample must serve traffic and activity")
		}
	}
	if k.reads != 1 {
		t.Fatalf("10 reads within the same sample window took %d device reads", k.reads)
	}
	k.err, active.nextPeerRead = errors.New("test netlink failure"), time.Time{}
	for range 10 {
		if err := refreshPeerSample(k, active, time.Minute); !errors.Is(err, ErrPeerStats) {
			t.Fatalf("must return the shared sample error: %v", err)
		}
	}
	if k.reads != 2 {
		t.Fatalf("next sample window retried the same native failure %d times", k.reads-1)
	}
}
