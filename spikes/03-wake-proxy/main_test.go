package main

import (
	"bytes"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestVarIntVectors(t *testing.T) {
	cases := map[int32][]byte{
		0:     {0x00},
		127:   {0x7f},
		128:   {0x80, 0x01},
		255:   {0xff, 0x01},
		25565: {0xdd, 0xc7, 0x01},
		-1:    {0xff, 0xff, 0xff, 0xff, 0x0f},
	}
	for v, want := range cases {
		got := appendVarInt(nil, v)
		if !bytes.Equal(got, want) {
			t.Errorf("encode %d: got %x want %x", v, got, want)
		}
		back, _, err := readVarInt(bytes.NewReader(want))
		if err != nil || back != v {
			t.Errorf("decode %x: got %d err %v", want, back, err)
		}
	}
}

func TestVarIntTooLong(t *testing.T) {
	if _, _, err := readVarInt(bytes.NewReader([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x01})); err == nil {
		t.Fatal("expected error for 6-byte varint")
	}
}

func handshakeFrame(proto int32, host string, port uint16, next int32) []byte {
	body := appendVarInt(nil, proto)
	body = appendString(body, host)
	body = append(body, byte(port>>8), byte(port))
	body = appendVarInt(body, next)
	var buf bytes.Buffer
	_ = writeFrame(&buf, 0x00, body)
	return buf.Bytes()
}

func TestReadHandshake(t *testing.T) {
	h, raw, err := readHandshake(bytes.NewReader(handshakeFrame(767, "mc.example.org", 25565, 2)))
	if err != nil {
		t.Fatal(err)
	}
	if h.Protocol != 767 || h.Host != "mc.example.org" || h.Port != 25565 || h.NextState != 2 {
		t.Fatalf("bad parse: %+v", h)
	}
	if len(raw) == 0 {
		t.Fatal("raw bytes must be kept for replay")
	}
}

func TestReadHandshakeRejectsBadInput(t *testing.T) {
	bad := [][]byte{
		{},
		{0x00},
		{0xff, 0xff, 0x7f},
		handshakeFrame(767, "x", 1, 9),
	}
	for i, in := range bad {
		if _, _, err := readHandshake(bytes.NewReader(in)); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func testProxy() (*proxy, chan struct{}) {
	woke := make(chan struct{}, 4)
	p := newProxy(config{backend: "127.0.0.1:1", motd: "zzz", kickMsg: "waking", cooldown: time.Minute, maxConns: 4})
	p.wake = func() { woke <- struct{}{} }
	return p, woke
}

func TestSleepingStatus(t *testing.T) {
	p, _ := testProxy()
	cli, srv := net.Pipe()
	go p.handle(srv)
	_ = cli.SetDeadline(time.Now().Add(3 * time.Second))
	defer cli.Close()

	_, _ = cli.Write(handshakeFrame(767, "h", 25565, 1))
	_ = writeFrame(cli, 0x00, nil) // status request
	payload, _, err := readFrame(cli, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	br := bytes.NewReader(payload[1:]) // skip packet id
	s, err := readString(br, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Description struct{ Text string } `json:"description"`
	}
	if err := json.Unmarshal([]byte(s), &v); err != nil || v.Description.Text != "zzz" {
		t.Fatalf("bad status %q err %v", s, err)
	}
}

func TestLoginWakesOnceAndKicks(t *testing.T) {
	p, woke := testProxy()
	for i := 0; i < 2; i++ {
		cli, srv := net.Pipe()
		go p.handle(srv)
		_ = cli.SetDeadline(time.Now().Add(3 * time.Second))
		_, _ = cli.Write(handshakeFrame(767, "h", 25565, 2))
		payload, _, err := readFrame(cli, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := readString(bytes.NewReader(payload[1:]), 1<<16)
		if !strings.Contains(s, "waking") {
			t.Fatalf("kick message missing: %q", s)
		}
		cli.Close()
	}
	select {
	case <-woke:
	case <-time.After(time.Second):
		t.Fatal("wake was not triggered")
	}
	select {
	case <-woke:
		t.Fatal("cooldown failed: woke twice")
	case <-time.After(200 * time.Millisecond):
	}
}
