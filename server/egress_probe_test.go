package server

// egress_probe_test.go -- offline tests for the egress probe.
// All servers are started locally by httptest and never touch the real internet -- otherwise CI would fail randomly on network jitter.

import (
	"context"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeIPServer starts a fake IP echo service. It uses documentation-only ranges to avoid confusion with real addresses.
func fakeIPServer(ip string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ip":"` + ip + `"}`))
	}))
}

func TestProbeOneUserAgent(t *testing.T) {
	for _, ua := range []string{"", "Captured-UA/1.0"} {
		t.Run(ua, func(t *testing.T) {
			t.Setenv("ARTEX_HTTP_USER_AGENT", ua)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.UserAgent(); ua == "" && !strings.HasPrefix(got, "Mozilla/5.0 ") {
					t.Errorf("random UA missing: %q", got)
				} else if ua != "" && got != ua {
					t.Errorf("User-Agent = %q, want %q", got, ua)
				}
				fmt.Fprint(w, `{"ip":"203.0.113.7"}`)
			}))
			defer server.Close()
			ip, err := probeOne(context.Background(), server.Client(), server.URL)
			if err != nil || ip != "203.0.113.7" {
				t.Fatalf("ip = %q, err = %v", ip, err)
			}
		})
	}
}

// TestProbeEgress covers probeEgress input/response shapes: success, invalid scheme, dead proxy, bad response, fallback.
// Each case brings its own server and assertions; on failure the t.Run name points straight at the case.
func TestProbeEgress(t *testing.T) {
	okSrv := fakeIPServer("203.0.113.7")
	defer okSrv.Close()
	htmlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body>access denied</body></html>"))
	}))
	defer htmlSrv.Close()
	deniedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer deniedSrv.Close()
	fallbackSrv := fakeIPServer("203.0.113.42")
	defer fallbackSrv.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Host {
		case strings.TrimPrefix(okSrv.URL, "http://"):
			_, _ = w.Write([]byte(`{"ip":"203.0.113.7"}`))
		case strings.TrimPrefix(htmlSrv.URL, "http://"):
			_, _ = w.Write([]byte("<html><body>access denied</body></html>"))
		case strings.TrimPrefix(deniedSrv.URL, "http://"):
			http.Error(w, "nope", http.StatusForbidden)
		case strings.TrimPrefix(fallbackSrv.URL, "http://"):
			_, _ = w.Write([]byte(`{"ip":"203.0.113.42"}`))
		default:
			http.Error(w, "unknown target", http.StatusBadGateway)
		}
	}))
	defer proxy.Close()

	cases := []struct {
		name    string
		proxy   string
		probes  []string
		timeout time.Duration
		check   func(t *testing.T, res egressProbeResult)
	}{
		{
			name: "gets IP via proxy", proxy: proxy.URL, probes: []string{okSrv.URL}, timeout: 5 * time.Second,
			check: func(t *testing.T, res egressProbeResult) {
				if !res.OK || res.ExitIP != "203.0.113.7" || res.Via != "http" {
					t.Fatalf("got %+v, want success with via=http and IP=203.0.113.7", res)
				}
			},
		},
		{
			// Use a duration assertion to confirm it didn't actually touch the network.
			name: "invalid scheme rejected locally", proxy: "ftp://127.0.0.1:21", probes: nil, timeout: time.Second,
			check: func(t *testing.T, res egressProbeResult) {
				if res.OK || res.Error == "" {
					t.Fatalf("invalid scheme should fail with a reason, got %+v", res)
				}
				if res.LatencyMS > 500 {
					t.Fatalf("format validation should happen locally, took %dms which is too long", res.LatencyMS)
				}
				// A nil slice serializes to JSON null, which crashes the frontend that treats it as an array.
				if res.Probes == nil {
					t.Fatal("probes must not be nil (it would serialize to null)")
				}
			},
		},
		{
			// Core regression of this change: a well-formed address whose port is closed must be detected.
			name: "dead proxy returns a reason", proxy: "socks5://127.0.0.1:1",
			probes: []string{"http://example.invalid"}, timeout: 2 * time.Second,
			check: func(t *testing.T, res egressProbeResult) {
				if res.OK {
					t.Fatal("a dead proxy should not succeed")
				}
				if len(res.Probes) == 0 || res.Probes[0].Error == "" {
					t.Fatalf("should try at least once and return a reason, got %+v", res.Probes)
				}
			},
		},
		{
			name: "HTML is not treated as an IP", proxy: proxy.URL, probes: []string{htmlSrv.URL}, timeout: 5 * time.Second,
			check: func(t *testing.T, res egressProbeResult) {
				if res.OK {
					t.Fatalf("anti-bot/error pages must not be treated as an IP, got exit_ip=%q", res.ExitIP)
				}
			},
		},
		{
			name: "falls back to the next address when the first fails", proxy: proxy.URL,
			probes: []string{deniedSrv.URL, fallbackSrv.URL}, timeout: 5 * time.Second,
			check: func(t *testing.T, res egressProbeResult) {
				if !res.OK || res.ExitIP != "203.0.113.42" {
					t.Fatalf("should fall back to the second address and succeed, got %+v", res)
				}
				if len(res.Probes) != 2 {
					t.Fatalf("should record two attempts, got %d", len(res.Probes))
				}
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.check(t, probeEgress(context.Background(), c.proxy, "", c.probes, c.timeout))
		})
	}
}

// TestProbeEgressThroughProxy verifies the request **really went through the proxy**, and also checks via / via_label are both filled in.
//
// It asserts "the proxy received the request", not "the result is correct": if Transport.Proxy were forgotten,
// the probe would still succeed (getting the IP directly), creating the illusion of "looks proxied but isn't".
// The fake proxy here doesn't forward; it answers with an IP directly -- for plain HTTP through a proxy Go sends it the absolute URI.
func TestProbeEgressThroughProxy(t *testing.T) {
	var proxied int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&proxied, 1)
		_, _ = w.Write([]byte(`{"ip":"198.51.100.9"}`))
	}))
	defer proxy.Close()

	res := probeEgress(context.Background(), proxy.URL, "", []string{"http://example.invalid/ip"}, 5*time.Second)
	if !res.OK {
		t.Fatalf("probe via proxy should succeed: %s / %+v", res.Error, res.Probes)
	}
	if atomic.LoadInt32(&proxied) == 0 {
		t.Fatal("the proxy received no request -- Transport is not using the proxy")
	}
	if res.ExitIP != "198.51.100.9" {
		t.Fatalf("egress IP = %q, want 198.51.100.9 returned by the proxy", res.ExitIP)
	}
	if res.Via != "http" || res.ViaLabel != "HTTP proxy" {
		t.Fatalf("wrong via/via_label: %q / %q", res.Via, res.ViaLabel)
	}
}

// TestProbeEgressTrustsCustomCA simulates the key "via MITM" path:
// without the CA it must fail (proving the trust step is required); with it, it succeeds.
func TestProbeEgressTrustsCustomCA(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"192.0.2.5"}`))
	}))
	defer srv.Close()

	caPath := filepath.Join(t.TempDir(), "ca.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(caPath, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	if res := probeEgress(context.Background(), "", "", []string{srv.URL}, 5*time.Second); res.OK {
		t.Fatal("should not succeed without trusting the self-signed CA")
	}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			http.Error(w, "CONNECT required", http.StatusMethodNotAllowed)
			return
		}
		upstream, err := net.Dial("tcp", r.Host)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		client, rw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			_ = upstream.Close()
			return
		}
		_, _ = fmt.Fprint(rw, "HTTP/1.1 200 Connection Established\r\n\r\n")
		_ = rw.Flush()
		go func() {
			_, _ = io.Copy(upstream, client)
			_ = upstream.Close()
		}()
		_, _ = io.Copy(client, upstream)
		_ = client.Close()
	}))
	defer proxy.Close()
	res := probeEgress(context.Background(), proxy.URL, caPath, []string{srv.URL}, 5*time.Second)
	if !res.OK || res.ExitIP != "192.0.2.5" {
		t.Fatalf("should get an IP after trusting the CA, got %+v / %+v", res.Error, res.Probes)
	}
}

// TestJudgeEgress verifies the "overall pass" rule: with a proxy configured, (2) decides; (1) only counts when (2) is skipped.
func TestJudgeEgress(t *testing.T) {
	ok := egressProbeResult{OK: true, ExitIP: "1.2.3.4"}
	bad := egressProbeResult{OK: false, Error: "x"}

	cases := []struct {
		name string
		rep  egressReport
		want bool
	}{
		{"no proxy configured: only (1) direct", egressReport{Checks: []egressCheck{
			{Key: "direct", Result: ok}, {Key: "global", Skipped: true},
		}}, true},
		{"proxy configured and reachable", egressReport{Checks: []egressCheck{
			{Key: "direct", Result: ok}, {Key: "global", Result: ok},
		}}, true},
		// Key rule: direct OK but proxy failing must fail overall, otherwise a green light would be shown.
		{"direct OK but proxy failing", egressReport{Checks: []egressCheck{
			{Key: "direct", Result: ok}, {Key: "global", Result: bad},
		}}, false},
		{"proxy OK, direct failing", egressReport{Checks: []egressCheck{
			{Key: "direct", Result: bad}, {Key: "global", Result: ok},
		}}, true},
		{"both rows fail", egressReport{Checks: []egressCheck{
			{Key: "direct", Result: bad}, {Key: "global", Result: bad},
		}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := judgeEgress(c.rep); got != c.want {
				t.Fatalf("got %v want %v", got, c.want)
			}
		})
	}
}

// TestEgressWarnings covers triggering and "must not trigger" for all five warnings.
// Each case declares substrings that "must appear" and "must not appear", locking both sides.
func TestEgressWarnings(t *testing.T) {
	okChecks := []egressCheck{
		{Key: "direct", Result: egressProbeResult{OK: true, ExitIP: "9.9.9.9"}},
		{Key: "global", Result: egressProbeResult{OK: true, ExitIP: "8.8.8.8"}},
	}
	sameIP := []egressCheck{
		{Key: "direct", Result: egressProbeResult{OK: true, ExitIP: "9.9.9.9"}},
		{Key: "global", Result: egressProbeResult{OK: true, ExitIP: "9.9.9.9"}},
	}
	proxyDown := []egressCheck{
		{Key: "direct", Result: egressProbeResult{OK: true, ExitIP: "9.9.9.9"}},
		{Key: "global", Result: egressProbeResult{OK: false, Error: "connection refused"}},
	}

	cases := []struct {
		name    string
		rep     egressReport
		pending bool
		saved   string
		want    string // substring that must appear (empty = not checked)
		wantNot string // substring that must not appear
	}{
		{"W2 capture off + socks5", egressReport{Capture: false, Configured: "socks5://1.2.3.4:1080", Checks: okChecks},
			false, "socks5://1.2.3.4:1080", "python urllib", ""},
		{"W2 no false positive: saved proxy is http", egressReport{Capture: false, Configured: "socks5://1.2.3.4:1080", Checks: okChecks},
			true, "http://1.2.3.4:8080", "", "python urllib"},
		{"W2 no false negative: only the saved one is socks5", egressReport{Capture: false, Configured: "http://1.2.3.4:8080", Checks: okChecks},
			true, "socks5://1.2.3.4:1080", "python urllib", ""},
		{"W2 not mentioned when (2) failed", egressReport{Capture: false, Configured: "socks5://1.2.3.4:1080", Checks: proxyDown},
			false, "socks5://1.2.3.4:1080", "", "python urllib"},
		{"W3 both rows have the same IP", egressReport{Configured: "http://1.2.3.4:8080", Checks: sameIP},
			false, "", "same egress IP", ""},
		{"W3 no false positive: different IPs", egressReport{Configured: "http://1.2.3.4:8080", Checks: okChecks},
			false, "", "", "same egress IP"},
		{"W4 capture on + no proxy", egressReport{Capture: true, Configured: ""},
			false, "", "direct", ""},
		{"W4 no false positive: a saved proxy still exists", egressReport{Capture: true, Configured: ""},
			true, "http://1.2.3.4:8080", "", "global proxy is empty"},
		{"W1 form value not saved", egressReport{Capture: false, Configured: "socks5://1.2.3.4:1080"},
			true, "", "not been saved yet", ""},
		{"W5 loopback 127.0.0.1", egressReport{Configured: "http://127.0.0.1:7897"},
			false, "", "loopback address", ""},
		{"W5 loopback localhost", egressReport{Configured: "socks5://localhost:1080"},
			false, "", "loopback address", ""},
		{"W5 no false positive: LAN address", egressReport{Configured: "http://192.168.1.5:8080"},
			false, "", "", "loopback address"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := egressWarnings(c.rep, c.pending, c.saved)
			if c.want != "" && !hasSubstr(w, c.want) {
				t.Fatalf("should contain %q, got %v", c.want, w)
			}
			if c.wantNot != "" && hasSubstr(w, c.wantNot) {
				t.Fatalf("should not contain %q, got %v", c.wantNot, w)
			}
		})
	}
}

// TestSchemeLabel ensures the UI never shows an unreadable fragment like "via http".
func TestSchemeLabel(t *testing.T) {
	cases := map[string]string{
		"http":    "HTTP proxy",
		"HTTPS":   "HTTPS proxy", // case-insensitive
		"socks5":  "SOCKS5 proxy",
		"socks5h": "SOCKS5 proxy",
		"socks4":  "SOCKS4 proxy", // fallback for unknown schemes: at least readable
	}
	for in, want := range cases {
		if got := schemeLabel(in); got != want {
			t.Errorf("schemeLabel(%q)=%q, want %q", in, got, want)
		}
	}
}

// TestEgressTarget locks the core decision: where exactly row (2) is sent.
// The third case (capture on + unsaved) is the easiest to get wrong -- naively going through MITM would test the old proxy.
func TestEgressTarget(t *testing.T) {
	const (
		cfg  = "http://10.0.0.9:8080"
		mitm = "http://127.0.0.1:8788"
		ca   = "/app/data/traffic/_ca/mitmproxy-ca-cert.pem"
	)

	cases := []struct {
		name      string
		cfg       string
		capture   bool
		pending   bool
		agentPrxy string
		wantAddr  string
		wantCA    string
		wantViaM  bool
	}{
		{"capture off: direct to form value", cfg, false, false, mitm, cfg, "", false},
		{"capture off + unsaved: still direct to form value", cfg, false, true, mitm, cfg, "", false},
		{"capture on + saved: via MITM with CA", cfg, true, false, mitm, mitm, ca, true},
		{"capture on + unsaved: skip MITM", cfg, true, true, mitm, cfg, "", false},
		{"empty proxy: send nothing", "", true, false, mitm, "", "", false},
		// Edge case: capture is on but no MITM address is available -> fall back to the form value; must not return an empty address.
		{"capture on but no MITM address available", cfg, true, false, "", cfg, "", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			addr, gotCA, viaM := egressTarget(c.cfg, c.capture, c.pending, c.agentPrxy, ca)
			if addr != c.wantAddr || gotCA != c.wantCA || viaM != c.wantViaM {
				t.Fatalf("got (addr=%q ca=%q viaMITM=%v), want (%q %q %v)",
					addr, gotCA, viaM, c.wantAddr, c.wantCA, c.wantViaM)
			}
		})
	}
}

// TestBuildProbeTransport covers the Transport's three invariants:
// direct doesn't read environment variables, a missing CA file errors out, and invalid CA content errors out too.
func TestBuildProbeTransport(t *testing.T) {
	// Can't test by t.Setenv then sending a request: ProxyFromEnvironment initializes only once per process,
	// so after an earlier case runs the env var has no effect and the test would be falsely green. Assert Proxy is nil directly instead.
	t.Run("direct does not read HTTP_PROXY", func(t *testing.T) {
		t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
		t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")
		tr, err := buildProbeTransport(nil, "")
		if err != nil {
			t.Fatalf("an empty CA should not error: %v", err)
		}
		if tr.Proxy != nil {
			t.Fatal("a direct Transport must not set Proxy, otherwise it would read HTTP_PROXY")
		}
	})

	t.Run("CA file does not exist", func(t *testing.T) {
		if _, err := buildProbeTransport(nil, "/nonexistent/ca.pem"); err == nil {
			t.Fatal("should return an error rather than silently degrading to a Transport that fails with x509")
		}
	})

	t.Run("CA content is not PEM", func(t *testing.T) {
		bad := filepath.Join(t.TempDir(), "bad.pem")
		if err := os.WriteFile(bad, []byte("not a pem"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := buildProbeTransport(nil, bad); err == nil {
			t.Fatal("should return an error")
		}
	})
}

// hasSubstr reports whether any warning in the list contains the given substring.
func hasSubstr(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// TestValidateProbeURL locks probe_url's allow boundary: private networks allowed, local and link-local rejected.
func TestValidateProbeURL(t *testing.T) {
	t.Setenv(repeaterAllowLocalEnv, "1") // probe_url must not be affected by the repeater's escape hatch

	ok := []string{
		"http://192.168.132.130:19000/", // the main use case of a custom probe service
		"https://api.ipify.org?format=json",
		"http://10.0.0.5:8080/",
		"https://172.16.10.20/",
		"http://example.com/",
	}
	for _, raw := range ok {
		if _, err := validateProbeURL(raw); err != nil {
			t.Fatalf("%s should be allowed, but got %v", raw, err)
		}
	}

	bad := map[string]string{
		"ftp://example.com/":             "only supports http / https",
		"file:///etc/passwd":             "only supports http / https",
		"/relative/path":                 "only supports http / https",
		"http:///nohost":                 "missing a host name",
		"http://127.0.0.1:8080/":         "refusing to access local",
		"http://localhost:8080/":         "refusing to access local",
		"http://169.254.169.254/latest/": "refusing to access local",
		"http://[::1]:8080/":             "refusing to access local",
	}
	for raw, want := range bad {
		_, err := validateProbeURL(raw)
		if err == nil {
			t.Fatalf("%s should be rejected", raw)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the error for %s should contain %q, got %v", raw, want, err)
		}
	}
}

// TestProbeCheckRedirect confirms per-hop redirect validation: cross-host, local, and too many hops are all cut off.
func TestProbeCheckRedirect(t *testing.T) {
	t.Setenv(repeaterAllowLocalEnv, "")

	via := []*http.Request{httptest.NewRequest(http.MethodGet, "https://api.ipify.org", nil)}
	if err := probeCheckRedirect(httptest.NewRequest(http.MethodGet, "https://api.ipify.org/ip", nil), via); err != nil {
		t.Fatalf("same-host redirect should be allowed, got %v", err)
	}
	if err := probeCheckRedirect(httptest.NewRequest(http.MethodGet, "https://ifconfig.me/ip", nil), via); err == nil {
		t.Fatal("a redirect across public hosts must be refused")
	}
	if err := probeCheckRedirect(httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8787/api/settings", nil), via); err == nil {
		t.Fatal("a redirect to localhost must be refused")
	}
	if err := probeCheckRedirect(httptest.NewRequest(http.MethodGet, "https://api.ipify.org", nil),
		[]*http.Request{via[0], via[0], via[0]}); err == nil {
		t.Fatal("more than 3 hops must be refused")
	}

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"203.0.113.9"}`))
	}))
	defer target.Close()
	redirector := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusFound))
	defer redirector.Close()
	_, err := (&http.Client{CheckRedirect: probeCheckRedirect}).Get(redirector.URL)
	if err == nil || !strings.Contains(err.Error(), "refusing cross-host redirect") {
		t.Fatalf("httptest cross-host 302 should fail, got %v", err)
	}
}

// TestProbeEgressBlocksLoopback confirms the dial phase really blocks local addresses (a fallback beyond URL validation,
// guarding against "becomes 127.0.0.1 only after DNS resolution").
func TestProbeEgressBlocksLoopback(t *testing.T) {
	t.Setenv(repeaterAllowLocalEnv, "1")
	srv := fakeIPServer("203.0.113.7")
	defer srv.Close()

	res := probeEgress(context.Background(), "", "", []string{srv.URL}, 2*time.Second)
	if res.OK {
		t.Fatalf("connecting to 127.0.0.1 should fail, got %+v", res)
	}
	if len(res.Probes) != 1 || !strings.Contains(res.Probes[0].Error, "refusing to access local") {
		t.Fatalf("the error should say a local address was refused, got %+v", res.Probes)
	}
	if strings.Contains(res.Probes[0].Error, repeaterAllowLocalEnv) {
		t.Fatalf("probe error should not mention the repeater local escape hatch, got %+v", res.Probes[0])
	}
}

// TestMaskSecrets confirms credentials don't leak into the UI through results.
func TestMaskSecrets(t *testing.T) {
	cases := map[string]string{
		"http://user:pass@192.168.1.5:8080": "http://***@192.168.1.5:8080",
		"http://192.168.1.5:8080":           "http://192.168.1.5:8080",
		`socks5://u:p@h:1080: dial tcp`:     "socks5://***@h:1080: dial tcp",
	}
	for in, want := range cases {
		if got := maskSecrets(in); got != want {
			t.Fatalf("maskSecrets(%q) = %q, want %q", in, got, want)
		}
	}
}
