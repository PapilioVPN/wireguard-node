package routing

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

func TestNativeRollbackAfterLostNFTAcknowledgement(t *testing.T) {
	if os.Getenv("WG_NODE_ROUTING_NATIVE") != "1" {
		t.Skip("run in a disposable network namespace")
	}
	nft, err := exec.LookPath("nft")
	if err != nil {
		t.Fatal(err)
	}
	links, err := netlink.NewHandle(unix.NETLINK_ROUTE)
	if err != nil {
		t.Fatal(err)
	}
	defer links.Close()
	lo, err := links.LinkByName("lo")
	if err != nil {
		t.Fatal(err)
	}
	if err := links.LinkSetUp(lo); err != nil {
		t.Fatal(err)
	}
	wrapped := filepath.Join(t.TempDir(), "nft")
	t.Setenv("WG_TEST_NFT", nft)
	if err := os.WriteFile(wrapped, []byte("#!/bin/sh\ncase \"$*\" in *' -f -'*) exec \"$WG_TEST_NFT\" \"$@\" >/dev/null;; esac\nexec \"$WG_TEST_NFT\" \"$@\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	p := &Plan{links: links, egress: lo.Attrs().Index, nft: wrapped, intent: config.Routing{
		EgressInterface: "lo", Masquerade: true, Policy: &config.PolicyRoute{Table: 20242, Priority: 18242},
	}}
	res, err := p.Apply("wgnative", 99, "ack_lost")
	if err == nil || res.nat == nil || res.nat.handle != 0 || res.route == nil || res.rule != nil {
		t.Fatalf("expected a kernel batch with lost acknowledgement after a native route write: state=%+v err=%v", res, err)
	}
	if handle, _, err := res.nat.observed(); err != nil || handle == 0 {
		t.Fatalf("lost ACK fixture did not actually install the NAT table: %d %v", handle, err)
	}
	before, err := policyRoutes(links, 20242)
	if err != nil || len(before) != 1 {
		t.Fatalf("lost ACK fixture did not actually install the policy route: %v %v", before, err)
	}
	if err := res.Remove(); err != nil {
		t.Fatal(err)
	}
	if handle, _, err := (&natTable{nft: nft, name: "pvn_wg_ack_lost"}).observed(); err != nil || handle != 0 {
		t.Fatalf("rollback did not remove the table by recovered handle: %d %v", handle, err)
	}
	if after, err := policyRoutes(links, 20242); err != nil || len(after) != 0 {
		t.Fatalf("rollback did not remove owned route: %v %v", after, err)
	}
}
