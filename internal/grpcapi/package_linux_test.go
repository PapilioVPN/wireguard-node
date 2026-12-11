package grpcapi_test

import (
	"context"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestPackagedTransports(t *testing.T) {
	socket := os.Getenv("WIREGUARD_NODE_PACKAGE_GRPC_SOCKET")
	if socket == "" {
		t.Skip("requires the installed package in a disposable network namespace")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, err := grpc.NewClient((&url.URL{Scheme: "unix", Path: socket}).String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := nodev1.NewNodeClient(conn)
	key, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	out, err := client.Start(ctx, &nodev1.StartRequest{Config: &nodev1.InterfaceConfig{InterfaceName: "wgpackagesmoke",
		PrivateKey: key.String(), Addresses: []string{"192.0.2.1/24"}},
		Routing: &nodev1.Routing{EgressInterface: "lo", Masquerade: true}})
	if err != nil || !out.GetInfo().GetStarted() || out.GetInfo().GetWireguardToolsVersion() == "" || !out.GetInfo().GetRouting().GetMasquerade() {
		t.Fatalf("packaged WireGuard start: %+v %v", out, err)
	}
	id := out.GetInfo().GetExecutionId()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_, _ = client.Stop(ctx, &nodev1.StopRequest{ExecutionId: id})
	})
	configuration, err := client.InspectInterface(ctx, &nodev1.InspectRequest{ExecutionId: id})
	if err != nil || configuration.GetPublicKey() != key.PublicKey().String() || configuration.GetListenPort() != 51820 {
		t.Fatalf("packaged WireGuard observed configuration: %+v %v", configuration, err)
	}
	if _, err := client.Stop(ctx, &nodev1.StopRequest{ExecutionId: id}); err != nil {
		t.Fatal(err)
	}
}
