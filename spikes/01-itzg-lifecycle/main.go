// Spike 01: can Go drive the full itzg/minecraft-server container lifecycle?
//
// THROWAWAY CODE. Its purpose is to answer questions (see README.md), not to be
// reused. It talks to the Docker-compatible REST API over a unix socket using
// only the standard library, which works for rootless Podman and for Docker.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"time"
)

const apiPrefix = "http://engine/v1.41" // host part is ignored; the socket decides

type engine struct{ hc *http.Client }

func newEngine(socket string) *engine {
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socket)
		},
	}
	return &engine{hc: &http.Client{Transport: tr}}
}

// call performs a request and returns the response body (max 1 MiB).
// 2xx and 304 (already in desired state) count as success.
func (e *engine) call(ctx context.Context, method, path string, q url.Values, body any) ([]byte, error) {
	resp, err := e.raw(ctx, method, path, q, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if (resp.StatusCode < 200 || resp.StatusCode > 299) && resp.StatusCode != http.StatusNotModified {
		return nil, fmt.Errorf("%s %s: HTTP %d: %s", method, path, resp.StatusCode, bytes.TrimSpace(data))
	}
	return data, nil
}

func (e *engine) raw(ctx context.Context, method, path string, q url.Values, body any) (*http.Response, error) {
	u := apiPrefix + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return e.hc.Do(req)
}

func (e *engine) pull(ctx context.Context, image string) error {
	resp, err := e.raw(ctx, http.MethodPost, "/images/create", url.Values{"fromImage": {image}}, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return fmt.Errorf("pull: HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(b))
	}
	// The pull is a stream of JSON objects; errors can appear inside a 200.
	dec := json.NewDecoder(resp.Body)
	for {
		var m struct {
			Status string `json:"status"`
			Error  string `json:"error"`
		}
		if err := dec.Decode(&m); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if m.Error != "" {
			return errors.New("pull: " + m.Error)
		}
	}
}

type createReq struct {
	Image        string              `json:"Image"`
	Env          []string            `json:"Env"`
	ExposedPorts map[string]struct{} `json:"ExposedPorts"`
	HostConfig   hostConfig          `json:"HostConfig"`
}

type hostConfig struct {
	PortBindings map[string][]portBinding `json:"PortBindings"`
	Memory       int64                    `json:"Memory"`
	PidsLimit    int64                    `json:"PidsLimit"`
	SecurityOpt  []string                 `json:"SecurityOpt"`
}

type portBinding struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

func (e *engine) create(ctx context.Context, name string, cr createReq) (string, error) {
	data, err := e.call(ctx, http.MethodPost, "/containers/create", url.Values{"name": {name}}, cr)
	if err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"Id"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

type inspect struct {
	State struct {
		Status  string `json:"Status"`
		Running bool   `json:"Running"`
		Health  *struct {
			Status string `json:"Status"`
		} `json:"Health"`
	} `json:"State"`
}

func (e *engine) inspect(ctx context.Context, id string) (*inspect, error) {
	data, err := e.call(ctx, http.MethodGet, "/containers/"+id+"/json", nil, nil)
	if err != nil {
		return nil, err
	}
	var in inspect
	return &in, json.Unmarshal(data, &in)
}

func (e *engine) start(ctx context.Context, id string) error {
	_, err := e.call(ctx, http.MethodPost, "/containers/"+id+"/start", nil, nil)
	return err
}

// stop sends SIGTERM, waits up to grace seconds, then SIGKILL. itzg traps
// SIGTERM and runs a graceful "stop" so the world is saved.
func (e *engine) stop(ctx context.Context, id string, grace int) error {
	_, err := e.call(ctx, http.MethodPost, "/containers/"+id+"/stop", url.Values{"t": {fmt.Sprint(grace)}}, nil)
	return err
}

func (e *engine) remove(ctx context.Context, id string) error {
	_, err := e.call(ctx, http.MethodDelete, "/containers/"+id, url.Values{"force": {"true"}, "v": {"true"}}, nil)
	return err
}

// waitReady uses the image's own HEALTHCHECK when present, otherwise falls
// back to a TCP dial of the published port.
func (e *engine) waitReady(ctx context.Context, id, hostPort string) error {
	for {
		in, err := e.inspect(ctx, id)
		if err != nil {
			return err
		}
		if !in.State.Running {
			return fmt.Errorf("container exited early (state %q); check logs", in.State.Status)
		}
		if in.State.Health != nil {
			if in.State.Health.Status == "healthy" {
				return nil
			}
		} else if c, err := net.DialTimeout("tcp", "127.0.0.1:"+hostPort, time.Second); err == nil {
			_ = c.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func defaultSocket() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "podman", "podman.sock")
	}
	return "/var/run/docker.sock"
}

func main() {
	var (
		socket  = flag.String("socket", defaultSocket(), "engine API unix socket (Podman or Docker)")
		image   = flag.String("image", "docker.io/itzg/minecraft-server:latest", "container image")
		version = flag.String("version", "LATEST", "Minecraft version (itzg VERSION variable)")
		port    = flag.String("port", "25570", "host port on 127.0.0.1")
		name    = flag.String("name", "nimbus-spike", "container name")
		hold    = flag.Duration("hold", 10*time.Second, "how long to keep the server running before stopping")
	)
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	eng := newEngine(*socket)

	step := func(label string, f func() error) {
		t := time.Now()
		if err := f(); err != nil {
			log.Fatalf("%-8s FAILED after %s: %v", label, time.Since(t).Round(time.Millisecond), err)
		}
		log.Printf("%-8s ok in %s", label, time.Since(t).Round(time.Millisecond))
	}

	// Idempotency: clear leftovers from a previous crashed run. (Reconcilers must be re-runnable.)
	_ = eng.remove(ctx, *name)

	var id string
	step("pull", func() error { return eng.pull(ctx, *image) })
	step("create", func() (err error) {
		id, err = eng.create(ctx, *name, createReq{
			Image: *image,
			Env: []string{
				// NOTE: the real product must record the user's EULA acceptance (A5, A10).
				"EULA=TRUE", "TYPE=VANILLA", "VERSION=" + *version, "MEMORY=1G",
			},
			ExposedPorts: map[string]struct{}{"25565/tcp": {}},
			HostConfig: hostConfig{
				PortBindings: map[string][]portBinding{"25565/tcp": {{HostIP: "127.0.0.1", HostPort: *port}}},
				Memory:       1536 << 20, // 1.5 GiB hard cap above the 1 GiB heap
				PidsLimit:    512,
				SecurityOpt:  []string{"no-new-privileges"},
			},
		})
		return
	})
	// Always clean up, even on Ctrl-C: use a fresh context because ctx is cancelled then.
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		t := time.Now()
		if err := eng.stop(cctx, id, 60); err != nil {
			log.Printf("stop     FAILED: %v", err)
		} else {
			log.Printf("stop     ok in %s (graceful)", time.Since(t).Round(time.Millisecond))
		}
		if err := eng.remove(cctx, id); err != nil {
			log.Printf("remove   FAILED: %v", err)
		} else {
			log.Printf("remove   ok")
		}
	}()

	step("start", func() error { return eng.start(ctx, id) })
	step("ready", func() error {
		rctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		return eng.waitReady(rctx, id, *port)
	})
	log.Printf("server reachable on 127.0.0.1:%s; holding for %s (Ctrl-C to stop early)", *port, *hold)
	select {
	case <-time.After(*hold):
	case <-ctx.Done():
	}
}
