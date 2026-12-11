// Package probe measures HTTP reachability through a selected Linux device.
package probe

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

var (
	ErrDisabled = errors.New("egress_probe_disabled")
	ErrBusy     = errors.New("egress_probe_busy")
	ErrEnded    = errors.New("egress_execution_ended")
)

type Result struct {
	Device             string `json:"device"`
	Reachable          bool   `json:"reachable"`
	HTTPStatus         int    `json:"http_status,omitempty"`
	ElapsedNanoseconds uint64 `json:"elapsed_nanoseconds"`
	ObservedUnix       int64  `json:"observed_unix"`
}

type Prober struct {
	url     string
	device  string
	timeout time.Duration
	slots   chan struct{}
}

// New configures a single operator-selected target. An empty URL disables
// probes and does not fall back to a public service.
func New(target, device string, timeout time.Duration) (*Prober, error) {
	if target == "" {
		if device != "" {
			return nil, errors.New("an egress device requires an egress URL")
		}
		return nil, nil
	}
	u, err := url.Parse(target)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.Fragment != "" || timeout <= 0 {
		return nil, errors.New("egress probe requires an HTTP or HTTPS URL without user info or fragment and a positive timeout")
	}
	if len(device) >= unix.IFNAMSIZ || strings.ContainsAny(device, "\x00/ \t\r\n") {
		return nil, errors.New("invalid egress device name")
	}
	return &Prober{url: u.String(), device: device, timeout: timeout, slots: make(chan struct{}, 4)}, nil
}

// Target is the reusable transport and cancellation for one execution.
type Target struct {
	probe  *Prober
	device string
	client http.Client
	life   context.Context
	close  context.CancelFunc
}

func (p *Prober) ForLink(name string, index int) *Target {
	if p == nil {
		return nil
	}
	device := name
	if p.device != "" {
		device = p.device
	}
	dialer := net.Dialer{Control: func(_, _ string, conn syscall.RawConn) error {
		var bindErr error
		err := conn.Control(func(fd uintptr) {
			if p.device != "" {
				bindErr = unix.BindToDevice(int(fd), p.device)
			} else {
				bindErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_BINDTOIFINDEX, index)
			}
		})
		return errors.Join(err, bindErr)
	}}
	ctx, cancel := context.WithCancel(context.Background())
	return &Target{probe: p, device: device, life: ctx, close: cancel, client: http.Client{
		Timeout: p.timeout,
		Transport: &http.Transport{
			DialContext: dialer.DialContext, DisableKeepAlives: true, MaxResponseHeaderBytes: 32 << 10,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (t *Target) Close() {
	if t != nil {
		t.close()
	}
}

func (t *Target) Run(ctx context.Context) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if t.life.Err() != nil {
		return Result{}, ErrEnded
	}
	select {
	case t.probe.slots <- struct{}{}:
		defer func() { <-t.probe.slots }()
	default:
		return Result{}, ErrBusy
	}
	call, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(t.life, cancel)
	defer stop()
	defer cancel()
	req, err := http.NewRequestWithContext(call, http.MethodHead, t.probe.url, nil)
	if err != nil {
		return Result{}, err
	}
	start := time.Now()
	reply, err := t.client.Do(req)
	now := time.Now()
	out := Result{Device: t.device, ElapsedNanoseconds: uint64(now.Sub(start)), ObservedUnix: now.Unix()}
	if err == nil {
		reply.Body.Close()
		out.Reachable, out.HTTPStatus = true, reply.StatusCode
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if t.life.Err() != nil {
		return Result{}, ErrEnded
	}
	return out, nil
}
