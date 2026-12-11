package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi"
	"github.com/PapilioVPN/wireguard-node/internal/httpapi"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
	"github.com/PapilioVPN/wireguard-node/internal/probe"
	"google.golang.org/grpc"
)

var version = "0.1.0-dev"

func main() {
	showVersion := flag.Bool("version", false, "print the Node version")
	httpSocket := flag.String("socket", "", "private Unix HTTP socket")
	grpcSocket := flag.String("grpc-socket", "", "private Unix gRPC socket")
	peerSample := flag.Duration("peer-sample-interval", 10*time.Second, "interval for sampling native WireGuard peer counters")
	egressURL := flag.String("egress-url", "", "optional HTTP or HTTPS reachability target")
	egressDevice := flag.String("egress-device", "", "bind probes to this device rather than the managed WireGuard interface")
	egressTimeout := flag.Duration("egress-timeout", 5*time.Second, "timeout for the outbound HEAD probe")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	prober, err := probe.New(*egressURL, *egressDevice, *egressTimeout)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := serve(ctx, *httpSocket, *grpcSocket, *peerSample, prober); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, httpPath, grpcPath string, peerSample time.Duration, prober *probe.Prober) error {
	httpListener, err := listenPrivate(httpPath)
	if err != nil {
		return err
	}
	defer httpListener.Close()
	grpcListener, err := listenPrivate(grpcPath)
	if err != nil {
		return err
	}
	defer grpcListener.Close()
	manager, err := lifecycle.New(version, peerSample, prober)
	if err != nil {
		return err
	}
	httpServer := &http.Server{Handler: httpapi.Handler(manager), ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	rpc := grpcapi.New(manager)
	done := make(chan error, 2)
	go func() { done <- httpServer.Serve(httpListener) }()
	go func() { done <- rpc.Serve(grpcListener) }()
	left := 2
	var result error
	select {
	case err := <-done:
		result = listenerError(err)
		left--
	case <-ctx.Done():
	}
	// End active execution streams before waiting for graceful transport shutdown.
	result = errors.Join(result, manager.Close())
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rpcDone := make(chan struct{})
	go func() {
		rpc.GracefulStop()
		close(rpcDone)
	}()
	if err := httpServer.Shutdown(shutdown); err != nil {
		result = errors.Join(result, err, httpServer.Close())
	}
	select {
	case <-rpcDone:
	case <-shutdown.Done():
		rpc.Stop()
		<-rpcDone
	}
	for range left {
		result = errors.Join(result, listenerError(<-done))
	}
	return result
}

func listenerError(err error) error {
	if errors.Is(err, http.ErrServerClosed) || errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}
