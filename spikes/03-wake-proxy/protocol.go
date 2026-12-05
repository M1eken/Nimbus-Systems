package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Minecraft Java protocol primitives needed by the wake proxy.
// Frame = VarInt length, then payload (VarInt packet id + body).

var errVarIntTooLong = errors.New("varint longer than 5 bytes")

const (
	maxHandshakeFrame = 1 << 10 // handshake packets are tiny; refuse more (deny by default)
	maxStatusFrame    = 1 << 10
	maxHostBytes      = 255 * 4
)

// readVarInt reads one VarInt byte by byte (never over-reads) and returns the raw bytes too.
func readVarInt(r io.Reader) (int32, []byte, error) {
	var val uint32
	var raw []byte
	var b [1]byte
	for i := 0; i < 5; i++ {
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, nil, err
		}
		raw = append(raw, b[0])
		val |= uint32(b[0]&0x7f) << (7 * uint(i))
		if b[0]&0x80 == 0 {
			return int32(val), raw, nil
		}
	}
	return 0, nil, errVarIntTooLong
}

func appendVarInt(buf []byte, v int32) []byte {
	u := uint32(v)
	for {
		if u&^0x7f == 0 {
			return append(buf, byte(u))
		}
		buf = append(buf, byte(u&0x7f)|0x80)
		u >>= 7
	}
}

// readFrame reads exactly one frame. raw is the complete on-the-wire bytes (for replay to the backend).
func readFrame(r io.Reader, max int) (payload, raw []byte, err error) {
	n, lenRaw, err := readVarInt(r)
	if err != nil {
		return nil, nil, err
	}
	if n < 1 || int(n) > max {
		return nil, nil, fmt.Errorf("frame length %d out of range 1..%d", n, max)
	}
	payload = make([]byte, n)
	if _, err = io.ReadFull(r, payload); err != nil {
		return nil, nil, err
	}
	return payload, append(lenRaw, payload...), nil
}

func writeFrame(w io.Writer, id int32, body []byte) error {
	payload := appendVarInt(nil, id)
	payload = append(payload, body...)
	frame := appendVarInt(nil, int32(len(payload)))
	frame = append(frame, payload...)
	_, err := w.Write(frame)
	return err
}

func appendString(buf []byte, s string) []byte {
	buf = appendVarInt(buf, int32(len(s)))
	return append(buf, s...)
}

func readString(r *bytes.Reader, maxBytes int) (string, error) {
	n, _, err := readVarInt(r)
	if err != nil {
		return "", err
	}
	if n < 0 || int(n) > maxBytes || int(n) > r.Len() {
		return "", fmt.Errorf("string length %d invalid", n)
	}
	b := make([]byte, n)
	_, err = io.ReadFull(r, b)
	return string(b), err
}

// Handshake is the first packet of every Java connection.
type Handshake struct {
	Protocol  int32
	Host      string
	Port      uint16
	NextState int32 // 1 = status (server list), 2 = login, 3 = transfer (1.20.5+)
}

func readHandshake(r io.Reader) (Handshake, []byte, error) {
	payload, raw, err := readFrame(r, maxHandshakeFrame)
	if err != nil {
		return Handshake{}, nil, err
	}
	br := bytes.NewReader(payload)
	id, _, err := readVarInt(br)
	if err != nil || id != 0x00 {
		return Handshake{}, nil, errors.New("first packet is not a handshake")
	}
	var h Handshake
	if h.Protocol, _, err = readVarInt(br); err != nil {
		return Handshake{}, nil, err
	}
	if h.Host, err = readString(br, maxHostBytes); err != nil {
		return Handshake{}, nil, err
	}
	if err = binary.Read(br, binary.BigEndian, &h.Port); err != nil {
		return Handshake{}, nil, err
	}
	if h.NextState, _, err = readVarInt(br); err != nil {
		return Handshake{}, nil, err
	}
	if h.NextState < 1 || h.NextState > 3 {
		return Handshake{}, nil, fmt.Errorf("invalid next state %d", h.NextState)
	}
	return h, raw, nil
}
