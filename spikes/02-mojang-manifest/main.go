// Spike 02: parse Mojang's version manifest and resolve a server download.
//
// THROWAWAY CODE. Core ideas worth keeping: strict size limits, host allowlist
// for every URL taken from remote data, and hash verification of the jar.
package main

import (
	"context"
	"crypto/sha1" //nolint:gosec // SHA-1 is what Mojang publishes; used for integrity matching, not security.
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultManifestURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

// Log4Shell (CVE-2021-44228). Heuristic by release date, to be refined by this spike:
// affected from roughly Minecraft 1.7 (late 2013) until the fix in 1.18.1 (2021-12-10).
var (
	log4jIntroduced = time.Date(2013, 10, 1, 0, 0, 0, 0, time.UTC)
	log4jFixed      = time.Date(2021, 12, 10, 0, 0, 0, 0, time.UTC)
)

type Manifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`
	Versions []Version `json:"versions"`
}

type Version struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // release, snapshot, old_beta, old_alpha
	URL         string    `json:"url"`
	ReleaseTime time.Time `json:"releaseTime"`
	SHA1        string    `json:"sha1"`
}

type Detail struct {
	ID        string `json:"id"`
	Downloads struct {
		Server *Download `json:"server"` // absent for very old versions
	} `json:"downloads"`
	JavaVersion struct {
		Component    string `json:"component"`
		MajorVersion int    `json:"majorVersion"`
	} `json:"javaVersion"`
}

type Download struct {
	SHA1 string `json:"sha1"`
	Size int64  `json:"size"`
	URL  string `json:"url"`
}

// ParseManifest decodes a manifest, refusing absurdly large or empty input.
func ParseManifest(r io.Reader) (*Manifest, error) {
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(r, 16<<20)).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	if len(m.Versions) == 0 || m.Latest.Release == "" {
		return nil, errors.New("manifest looks empty or malformed")
	}
	return &m, nil
}

func (m *Manifest) Find(id string) (Version, bool) {
	for _, v := range m.Versions {
		if v.ID == id {
			return v, true
		}
	}
	return Version{}, false
}

// Log4ShellAffected reports whether a version is likely vulnerable (see heuristic above).
func Log4ShellAffected(v Version) bool {
	if v.Type != "release" && v.Type != "snapshot" {
		return false
	}
	return !v.ReleaseTime.Before(log4jIntroduced) && v.ReleaseTime.Before(log4jFixed)
}

// allowedURL: URLs inside remote JSON are attacker-influenced data (SSRF, B10).
// Only https to *.mojang.com is acceptable.
func allowedURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" {
		return fmt.Errorf("scheme %q not allowed", u.Scheme)
	}
	h := strings.ToLower(u.Hostname())
	if h != "mojang.com" && !strings.HasSuffix(h, ".mojang.com") {
		return fmt.Errorf("host %q not allowed", h)
	}
	return nil
}

// VerifySHA1 streams r and compares with the expected hex digest.
func VerifySHA1(r io.Reader, want string) error {
	h := sha1.New() //nolint:gosec // see import comment
	if _, err := io.Copy(h, r); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("sha1 mismatch: got %s want %s", got, want)
	}
	return nil
}

func newClient() *http.Client {
	return &http.Client{
		Timeout: 5 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			return allowedURL(req.URL.String()) // re-validate every hop
		},
	}
}

func get(ctx context.Context, c *http.Client, raw string) (*http.Response, error) {
	if err := allowedURL(raw); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: HTTP %d", raw, resp.StatusCode)
	}
	return resp, nil
}

func main() {
	var (
		file   = flag.String("file", "", "read manifest from a local file instead of the network")
		id     = flag.String("id", "", "resolve this version id (default: latest release)")
		verify = flag.Bool("verify", false, "download the server jar (streamed, not saved) and verify its SHA-1")
	)
	flag.Parse()
	ctx := context.Background()
	c := newClient()

	var src io.ReadCloser
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			log.Fatal(err)
		}
		src = f
	} else {
		resp, err := get(ctx, c, defaultManifestURL)
		if err != nil {
			log.Fatal(err)
		}
		src = resp.Body
	}
	m, err := ParseManifest(src)
	src.Close()
	if err != nil {
		log.Fatal(err)
	}

	counts, affected := map[string]int{}, 0
	for _, v := range m.Versions {
		counts[v.Type]++
		if Log4ShellAffected(v) {
			affected++
		}
	}
	fmt.Printf("latest release=%s snapshot=%s\n", m.Latest.Release, m.Latest.Snapshot)
	fmt.Printf("versions by type: %v\n", counts)
	fmt.Printf("likely Log4Shell-affected: %d\n", affected)

	want := *id
	if want == "" {
		want = m.Latest.Release
	}
	v, ok := m.Find(want)
	if !ok {
		log.Fatalf("version %q not in manifest", want)
	}
	fmt.Printf("resolved %s (%s, released %s) log4shell=%v\n", v.ID, v.Type, v.ReleaseTime.Format(time.DateOnly), Log4ShellAffected(v))
	if *file != "" {
		return // offline mode stops here
	}

	resp, err := get(ctx, c, v.URL)
	if err != nil {
		log.Fatal(err)
	}
	var d Detail
	err = json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&d)
	resp.Body.Close()
	if err != nil {
		log.Fatal(err)
	}
	if d.Downloads.Server == nil {
		log.Fatalf("%s has no server download", v.ID)
	}
	fmt.Printf("java %d (%s); server jar %d bytes sha1=%s\n", d.JavaVersion.MajorVersion, d.JavaVersion.Component, d.Downloads.Server.Size, d.Downloads.Server.SHA1)

	if *verify {
		jr, err := get(ctx, c, d.Downloads.Server.URL)
		if err != nil {
			log.Fatal(err)
		}
		defer jr.Body.Close()
		if err := VerifySHA1(jr.Body, d.Downloads.Server.SHA1); err != nil {
			log.Fatal(err)
		}
		fmt.Println("jar hash verified")
	}
}
