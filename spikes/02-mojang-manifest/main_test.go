package main

import (
	"strings"
	"testing"
)

// Illustrative fixture (shape matches Mojang's v2 manifest; dates approximate).
const fixture = `{
 "latest": {"release": "1.21.4", "snapshot": "25w01a"},
 "versions": [
  {"id":"25w01a","type":"snapshot","url":"https://piston-meta.mojang.com/a.json","releaseTime":"2025-01-02T10:00:00+00:00","sha1":"aa"},
  {"id":"1.21.4","type":"release","url":"https://piston-meta.mojang.com/b.json","releaseTime":"2024-12-03T10:00:00+00:00","sha1":"bb"},
  {"id":"1.18.1","type":"release","url":"https://piston-meta.mojang.com/c.json","releaseTime":"2021-12-10T08:00:00+00:00","sha1":"cc"},
  {"id":"1.18","type":"release","url":"https://piston-meta.mojang.com/d.json","releaseTime":"2021-11-30T10:00:00+00:00","sha1":"dd"},
  {"id":"1.16.5","type":"release","url":"https://piston-meta.mojang.com/e.json","releaseTime":"2021-01-15T10:00:00+00:00","sha1":"ee"},
  {"id":"1.6.4","type":"release","url":"https://piston-meta.mojang.com/f.json","releaseTime":"2013-09-19T10:00:00+00:00","sha1":"ff"},
  {"id":"a1.0.4","type":"old_alpha","url":"https://piston-meta.mojang.com/g.json","releaseTime":"2010-07-01T10:00:00+00:00","sha1":"gg"}
 ]}`

func TestParseAndFind(t *testing.T) {
	m, err := ParseManifest(strings.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if m.Latest.Release != "1.21.4" || len(m.Versions) != 7 {
		t.Fatalf("unexpected parse: %+v", m.Latest)
	}
	if _, ok := m.Find("1.16.5"); !ok {
		t.Fatal("1.16.5 not found")
	}
	if _, ok := m.Find("nope"); ok {
		t.Fatal("found a version that does not exist")
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	for _, in := range []string{``, `{}`, `not json`, `{"latest":{"release":"x"},"versions":[]}`} {
		if _, err := ParseManifest(strings.NewReader(in)); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

func TestLog4Shell(t *testing.T) {
	m, _ := ParseManifest(strings.NewReader(fixture))
	want := map[string]bool{"1.21.4": false, "1.18.1": false, "1.18": true, "1.16.5": true, "1.6.4": false, "a1.0.4": false}
	for id, exp := range want {
		v, _ := m.Find(id)
		if got := Log4ShellAffected(v); got != exp {
			t.Errorf("%s: got %v want %v", id, got, exp)
		}
	}
}

func TestAllowedURL(t *testing.T) {
	ok := []string{"https://piston-meta.mojang.com/x", "https://piston-data.mojang.com/y.jar", "https://mojang.com/"}
	bad := []string{"http://piston-meta.mojang.com/x", "https://evil.com/", "https://mojang.com.evil.com/", "https://127.0.0.1/", "file:///etc/passwd", "https://notmojang.com/"}
	for _, u := range ok {
		if err := allowedURL(u); err != nil {
			t.Errorf("%s should be allowed: %v", u, err)
		}
	}
	for _, u := range bad {
		if err := allowedURL(u); err == nil {
			t.Errorf("%s should be rejected", u)
		}
	}
}

func TestVerifySHA1(t *testing.T) {
	// sha1("abc") is a well-known test vector.
	const abc = "a9993e364706816aba3e25717850c26c9cd0d89d"
	if err := VerifySHA1(strings.NewReader("abc"), abc); err != nil {
		t.Fatal(err)
	}
	if err := VerifySHA1(strings.NewReader("abd"), abc); err == nil {
		t.Fatal("expected mismatch")
	}
}
