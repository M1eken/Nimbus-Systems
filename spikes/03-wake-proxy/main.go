// Spike 03: a lazymc-style wake-on-join proxy for Minecraft Java.
//
// THROWAWAY CODE. Behaviour:
//   - backend reachable  -> replay the handshake and splice bytes both ways;
//   - backend asleep + status request -> answer with a "sleeping" MOTD;
//   - backend asleep + login attempt  -> trigger the wake command (rate limited),
//     then disconnect the player with a friendly message.
//
// Wake is only triggered after a COMPLETE, VALID handshake (design B7).
// Not implemented on purpose: PROXY protocol, Bedrock/UDP, per-IP limits.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"time"
)

type config struct {
	listen, backend, wakeCmd string
	motd, kickMsg            string
	cooldown                 time.Duration
	maxConns                 int
}

type proxy struct {
	cfg      config
	mu       sync.Mutex
	lastWake time.Time
	wake     func() // injectable for tests
	sem      chan struct{}
}

func newProxy(cfg config) *proxy {
	p := &proxy{cfg: cfg, sem: make(chan struct{}, cfg.maxConns)}
	p.wake = p.runWakeCmd
	return p
}

func (p *proxy) runWakeCmd() {
	args := strings.Fields(p.cfg.wakeCmd)
	if len(args) == 0 {
		log.Print("wake requested (no -wake-cmd configured)")
		return
	}
	log.Printf("wake: running %q", p.cfg.wakeCmd)
	if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil { // no shell: no injection
		log.Printf("wake command failed: %v: %s", err, out)
	}
}

// requestWake is rate limited so scanners and impatient players cannot spam starts.
func (p *proxy) requestWake() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if time.Since(p.lastWake) < p.cfg.cooldown {
		return false
	}
	p.lastWake = time.Now()
	go p.wake()
	return true
}

func (p *proxy) handle(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second)) // slowloris protection
	hs, raw, err := readHandshake(c)
	if err != nil {
		log.Printf("%s: bad handshake: %v", c.RemoteAddr(), err)
		return
	}

	if be, err := net.DialTimeout("tcp", p.cfg.backend, 500*time.Millisecond); err == nil {
		defer be.Close()
		if _, err := be.Write(raw); err != nil {
			return
		}
		_ = c.SetDeadline(time.Time{}) // gameplay: no deadline
		pipe(c, be)
		return
	}

	switch hs.NextState {
	case 1:
		p.serveStatus(c, hs)
	default:
		woke := p.requestWake()
		log.Printf("%s: login while asleep (host=%q) wake-triggered=%v", c.RemoteAddr(), hs.Host, woke)
		msg, _ := json.Marshal(map[string]string{"text": p.cfg.kickMsg})
		_ = writeFrame(c, 0x00, appendString(nil, string(msg))) // Login Disconnect
	}
}

func (p *proxy) serveStatus(c net.Conn, hs Handshake) {
	payload, _, err := readFrame(c, maxStatusFrame)
	if err != nil || len(payload) != 1 || payload[0] != 0x00 {
		return
	}
	resp, _ := json.Marshal(map[string]any{
		"version":     map[string]any{"name": "Sleeping", "protocol": hs.Protocol}, // echo so clients do not show "outdated"
		"players":     map[string]any{"max": 0, "online": 0},
		"description": map[string]string{"text": p.cfg.motd},
	})
	if writeFrame(c, 0x00, appendString(nil, string(resp))) != nil {
		return
	}
	// Optional ping: id 0x01 + 8 byte payload, echoed back.
	ping, _, err := readFrame(c, maxStatusFrame)
	if err != nil || len(ping) != 9 || ping[0] != 0x01 {
		return
	}
	_ = writeFrame(c, 0x01, ping[1:])
}

func pipe(a, b net.Conn) {
	done := make(chan struct{}, 2)
	cp := func(dst, src net.Conn) { _, _ = io.Copy(dst, src); done <- struct{}{} }
	go cp(a, b)
	go cp(b, a)
	<-done
	_ = a.Close() // one side ended: tear down the other direction too
	_ = b.Close()
	<-done
}

func (p *proxy) serve(ctx context.Context, ln net.Listener) {
	go func() { <-ctx.Done(); _ = ln.Close() }()
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		select {
		case p.sem <- struct{}{}: // connection cap
			go func() { defer func() { <-p.sem }(); p.handle(c) }()
		default:
			_ = c.Close()
		}
	}
}

func main() {
	var cfg config
	flag.StringVar(&cfg.listen, "listen", "127.0.0.1:25565", "address players connect to")
	flag.StringVar(&cfg.backend, "backend", "127.0.0.1:25570", "the real Minecraft server (see spike 01)")
	flag.StringVar(&cfg.wakeCmd, "wake-cmd", "", "command to start the server, e.g. 'go run ./spikes/01-itzg-lifecycle -hold 10m'")
	flag.StringVar(&cfg.motd, "motd", "Server is sleeping. Join to wake it up!", "MOTD shown while asleep")
	flag.StringVar(&cfg.kickMsg, "kick", "Server is waking up. Please reconnect in about 30 seconds.", "disconnect message")
	flag.DurationVar(&cfg.cooldown, "cooldown", time.Minute, "minimum time between wake attempts")
	flag.IntVar(&cfg.maxConns, "max-conns", 256, "concurrent connection cap")
	flag.Parse()

	ln, err := net.Listen("tcp", cfg.listen)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Printf("listening on %s -> backend %s", cfg.listen, cfg.backend)
	newProxy(cfg).serve(ctx, ln)
}
