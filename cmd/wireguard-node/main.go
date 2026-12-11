package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi"
	"github.com/PapilioVPN/wireguard-node/internal/httpapi"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
	"google.golang.org/grpc"
)

const version = "0.1.0-dev"

func main() {
	socket := flag.String("socket", "", "absolute Unix HTTP socket path")
	rpcSocket := flag.String("grpc-socket", "", "absolute Unix gRPC socket path")
	printVersion := flag.Bool("version", false, "print WireGuard Node version")
	flag.Parse()
	if *printVersion {
		fmt.Println(version)
		return
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := serve(ctx, *socket, *rpcSocket); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, socket, rpcSocket string) error {
	listener, err := listenPrivate(socket)
	if err != nil {
		return err
	}
	defer listener.Close()
	rpcListener, err := listenPrivate(rpcSocket)
	if err != nil {
		return err
	}
	defer rpcListener.Close()
	manager, err := lifecycle.New(version)
	if err != nil {
		return err
	}
	httpServer := &http.Server{Handler: httpapi.Handler(manager), ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	rpc := grpcapi.New(manager)
	done := make(chan error, 2)
	go func() { done <- httpServer.Serve(listener) }()
	go func() { done <- rpc.Serve(rpcListener) }()
	remaining := 2
	var result error
	select {
	case err := <-done:
		result = listenerError(err)
		remaining--
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rpcDone := make(chan struct{})
	go func() { rpc.GracefulStop(); close(rpcDone) }()
	if err := httpServer.Shutdown(shutdown); err != nil {
		result = errors.Join(result, err, httpServer.Close())
	}
	select {
	case <-rpcDone:
	case <-shutdown.Done():
		rpc.Stop()
		<-rpcDone
	}
	for range remaining {
		result = errors.Join(result, listenerError(<-done))
	}
	return errors.Join(result, manager.Close())
}

func listenPrivate(socket string) (*net.UnixListener, error) {
	if !filepath.IsAbs(socket) || filepath.Clean(socket) != socket {
		return nil, errors.New("socket path must be absolute and clean")
	}
	info, err := os.Lstat(filepath.Dir(socket))
	if err != nil {
		return nil, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm() != 0700 || st.Uid != uint32(os.Geteuid()) {
		return nil, errors.New("socket directory must be owned by the daemon user and have mode 0700")
	}
	return net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
}

func listenerError(err error) error {
	if errors.Is(err, http.ErrServerClosed) || errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}
