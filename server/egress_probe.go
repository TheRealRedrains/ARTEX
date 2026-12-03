package server

// egress_probe.go -- connectivity probe for the global egress proxy.
//
// Saving settings.global_proxy only validates the format and sends not a single byte, so a dead proxy can be saved successfully.
// Here we actually send probe requests: (1) the direct egress IP, (2) the egress IP via this proxy.
// Where (2) is sent is decided by egressTarget -- the only place in this file that needs a decision.

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/Autumn-27/artex/internal/httpidentity"
	"github.com/Autumn-27/artex/traffic"
)

const settingEgressProbeURL = "egress_probe_url"

// defaultEgressProbes are tried in order, stopping at the first success; used when no custom address is set.
var defaultEgressProbes = []string{
	"https://api.ipify.org?format=json", // returns {"ip":"1.2.3.4"}
	"https://ifconfig.me/ip",            // returns plain text 1.2.3.4
}

func (m *Manager) EgressProbeURL() string {
	if m == nil || m.pg == nil {
		return ""
	}
	raw, _, _ := m.pg.GetSetting(settingEgressProbeURL)
	return strings.TrimSpace(raw)
}

// egressProbes reads settings for every probe so saves take effect without a restart.
func (m *Manager) egressProbes() []string {
	if raw := m.EgressProbeURL(); raw != "" {
		return []string{raw}
	}
	return defaultEgressProbes
}

// validateProbeURL only allows absolute http(s) addresses that point to "non-local, non-link-local" hosts.
//
// This endpoint requires login, but we still block: an agent may be lured by a target page into calling it, and "local" inside a container is ARTEX
// itself (management port, cloud metadata 169.254.169.254). **Private network addresses are deliberately allowed** -- the main use of a custom probe service
// is an internal echo service; blocking 192.168/10/172.16 would make this feature useless.
func validateProbeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("probe_url is not a valid URL")
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return "", errors.New("probe_url only supports http / https")
	}
	if u.Host == "" || u.Hostname() == "" {
		return "", errors.New("probe_url is missing a host name")
	}
	if err := probeCheckURL(u); err != nil {
		return "", err
	}
	return raw, nil
}

// probeCheckRedirect validates every hop, blocking bypasses like "public address 302s to 127.0.0.1".
func probeCheckRedirect(next *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return errors.New("too many redirects")
	}
	if len(via) > 0 && next.URL.Host != via[0].URL.Host {
		return fmt.Errorf("refusing cross-host redirect (%s -> %s)", via[0].URL.Host, next.URL.Host)
	}
	return probeCheckURL(next.URL)
}

// probeCheckURL rejects only loopback, link-local, unspecified, and multicast
// destinations. RFC1918 addresses remain valid for intranet echo services.
func probeCheckURL(u *url.URL) error {
	host := strings.TrimSuffix(strings.TrimSpace(u.Hostname()), ".")
	if zone := strings.IndexByte(host, '%'); zone >= 0 {
		host = host[:zone]
	}
	ip := net.ParseIP(host)
	if ip == nil && repeaterLooksNumericHost(host) {
		var ok bool
		ip, ok = repeaterParseLegacyIPv4(host)
		if !ok {
			return fmt.Errorf("refusing unresolvable numeric host address %q", host)
		}
	}
	if strings.EqualFold(host, "localhost") || (ip != nil && probeIsBlockedDialIP(ip)) {
		return errors.New("refusing to access local/link-local address")
	}
	return nil
}

func probeIsBlockedDialIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

// probeBlockSensitiveDial is always enabled for direct probes. Unlike the
// repeater, probe_url has no local-target escape hatch.
func probeBlockSensitiveDial(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("cannot resolve target address %q", host)
	}
	if probeIsBlockedDialIP(ip) {
		return fmt.Errorf("refusing to access local/link-local address %s", ip)
	}
	return nil
}

// userinfoRe matches user:pass@ in a URL.
var userinfoRe = regexp.MustCompile(`://[^/@\s]+@`)

// maskSecrets strips the username and password from a URL. They would end up in Configured / Path / probes[].error,
// all three of which are rendered by the UI or written to logs.
func maskSecrets(s string) string { return userinfoRe.ReplaceAllString(s, "://***@") }

// egressAttempt keeps the failure reason for each address, so we can tell "cannot reach the proxy" from "proxy reachable but no internet egress".
type egressAttempt struct {
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	IP        string `json:"ip,omitempty"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

// egressProbeResult summarizes the probe of one path shape.
type egressProbeResult struct {
	OK        bool            `json:"ok"`
	ExitIP    string          `json:"exit_ip,omitempty"` // egress IP as seen by the outside world
	Via       string          `json:"via,omitempty"`     // direct / http / https / socks5
	ViaLabel  string          `json:"via_label,omitempty"`
	LatencyMS int64           `json:"latency_ms"`
	Error     string          `json:"error,omitempty"`
	Probes    []egressAttempt `json:"probes"` // per-address details, for troubleshooting
}

// egressCheck is one row in the report, corresponding to one path shape.
type egressCheck struct {
	Key        string            `json:"key"`   // direct | global
	Label      string            `json:"label"` // human-readable label, displayed directly by the frontend
	Path       string            `json:"path"`  // proxy address actually used (empty = direct)
	Skipped    bool              `json:"skipped,omitempty"`
	SkipReason string            `json:"skip_reason,omitempty"`
	SkipCode   string            `json:"skip_code,omitempty"`
	Result     egressProbeResult `json:"result"`
}

// egressReport is the response body of POST /api/settings/proxy/test.
type egressReport struct {
	OK             bool             `json:"ok"`          // based on "(2) via global proxy"; when no proxy is configured, based on "(1) direct"
	Capture        bool             `json:"capture"`     // whether traffic capture is currently enabled
	Configured     string           `json:"configured"`  // global_proxy submitted by the form
	AgentProxy     string           `json:"agent_proxy"` // actual return value of ProxyAddr()
	Checks         []egressCheck    `json:"checks"`
	Warnings       []string         `json:"warnings,omitempty"`
	WarningDetails []productMessage `json:"warning_details,omitempty"`
}

// probeEgress touches neither the database nor the Server, so tests can call it directly, fully offline.
func probeEgress(ctx context.Context, proxyRaw, caPEMPath string, probes []string, timeout time.Duration) egressProbeResult {
	start := time.Now()

	// Reuse the traffic package's validation so that "what counts as a valid proxy" is defined in exactly one place.
	var proxyURL *url.URL
	if strings.TrimSpace(proxyRaw) != "" {
		u, err := traffic.ValidateProxyURL(proxyRaw)
		if err != nil {
			return egressProbeResult{
				OK:        false,
				Error:     maskSecrets(err.Error()),
				LatencyMS: time.Since(start).Milliseconds(),
				// An empty slice, not nil: nil serializes to JSON null, which breaks the frontend that treats it as an array.
				Probes: []egressAttempt{},
			}
		}
		proxyURL = u
	}

	tr, caErr := buildProbeTransport(proxyURL, caPEMPath)

	client := &http.Client{
		Transport: tr,
		// 2 seconds wider than ctx, so ctx expires first and the error reads "context deadline exceeded".
		Timeout:       timeout + 2*time.Second,
		CheckRedirect: probeCheckRedirect,
	}

	attempts := make([]egressAttempt, 0, len(probes))
	for _, target := range probes {
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		t0 := time.Now()
		ip, err := probeOne(reqCtx, client, target)
		cancel()

		a := egressAttempt{URL: maskSecrets(target), LatencyMS: time.Since(t0).Milliseconds()}
		if err != nil {
			a.Error = maskSecrets(err.Error())
			// Only add a note for certificate errors; otherwise an unreachable proxy would also get an irrelevant CA note.
			// It must go into probes[].error -- that is what the UI renders, not result.error.
			if caErr != nil && strings.Contains(a.Error, "certificate") {
				a.Error = "traffic capture CA is unavailable (" + caErr.Error() + "): the certificate error may be caused by this. " + a.Error
			}
		} else {
			a.OK, a.IP = true, ip
		}
		attempts = append(attempts, a)

		if a.OK {
			// via describes the proxy protocol, not the network type of the egress.
			via, viaLabel := "direct", "Direct"
			if proxyURL != nil {
				via, viaLabel = proxyURL.Scheme, schemeLabel(proxyURL.Scheme)
			}
			return egressProbeResult{
				OK:        true,
				ExitIP:    ip,
				Via:       via,
				ViaLabel:  viaLabel,
				LatencyMS: time.Since(start).Milliseconds(),
				Probes:    attempts,
			}
		}
	}

	return egressProbeResult{
		OK:        false,
		Error:     "all probe addresses failed",
		LatencyMS: time.Since(start).Milliseconds(),
		Probes:    attempts,
	}
}

// schemeLabel turns a protocol name into something readable ("http" -> "HTTP proxy").
func schemeLabel(scheme string) string {
	switch strings.ToLower(scheme) {
	case "http":
		return "HTTP proxy"
	case "https":
		return "HTTPS proxy"
	case "socks5", "socks5h":
		return "SOCKS5 proxy"
	default:
		return strings.ToUpper(scheme) + " proxy"
	}
}

// buildProbeTransport must not use http.DefaultTransport: its Proxy reads HTTP_PROXY from the container,
// so "testing direct" would actually go through a proxy. Leaving Proxy nil here is what makes it truly direct.
func buildProbeTransport(proxyURL *url.URL, caPEMPath string) (*http.Transport, error) {
	tr := &http.Transport{
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: 8 * time.Second,
	}
	if proxyURL != nil {
		tr.Proxy = http.ProxyURL(proxyURL)
	} else {
		// When direct, check again at dial time: blocks "becomes 127.0.0.1 only after DNS resolution" (DNS rebinding).
		// Not installed when going through a proxy -- then we dial the proxy address, and a local proxy on 127.0.0.1 configured by the user is allowed.
		tr.DialContext = (&net.Dialer{Timeout: 10 * time.Second, Control: probeBlockSensitiveDial}).DialContext
	}
	// Don't panic if the CA is unavailable; return the reason to be included in the failure reason -- otherwise you'd only see x509 and not the real cause.
	if path := strings.TrimSpace(caPEMPath); path != "" {
		pemBytes, err := os.ReadFile(path)
		if err != nil {
			return tr, fmt.Errorf("cannot read %s", path)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pemBytes) {
			return tr, fmt.Errorf("%s is not valid PEM", path)
		}
		tr.TLSClientConfig = &tls.Config{RootCAs: pool}
	}
	return tr, nil
}

// probeOne supports JSON ({"ip":"..."}) and plain text; if it can't recognize the response it errors out, never guessing an IP.
func probeOne(ctx context.Context, client *http.Client, target string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", err
	}
	httpidentity.Apply(req)

	resp, err := client.Do(req)
	if err != nil {
		// Return as-is: dial refused / deadline exceeded / x509 each correspond to a different failure.
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var v struct {
		IP string `json:"ip"`
	}
	if json.Unmarshal(body, &v) == nil && v.IP != "" {
		if net.ParseIP(strings.TrimSpace(v.IP)) == nil {
			return "", errors.New("the ip field in the response is not a valid IP")
		}
		return strings.TrimSpace(v.IP), nil
	}

	// net.ParseIP also rejects HTML (anti-bot pages, proxy error pages).
	if s := strings.TrimSpace(string(body)); net.ParseIP(s) != nil {
		return s, nil
	}
	return "", fmt.Errorf("could not parse an IP from the response (received %d bytes; possibly an anti-bot page or proxy error page)", len(body))
}

// egressTarget decides where (2) sends the request:
//
//	capture off -> form value; capture on + saved -> MITM; capture on + unsaved -> form value (skip MITM)
//
// The third case must not go through MITM: MITM's upstream is only updated by SetGlobalProxy and can't see the new value in the request body,
// so going through it would only test the old proxy. viaMITM lets the caller relax the timeout.
func egressTarget(cfg string, capture, pending bool, agentProxy, agentCA string) (addr, ca string, viaMITM bool) {
	if cfg == "" {
		return "", "", false
	}
	if capture && !pending && agentProxy != "" {
		return agentProxy, agentCA, true
	}
	return cfg, "", false
}

// testEgressProxy's semantics match testWebSearch: the address comes from the request body (can test without saving),
// empty = test direct, always returns 200 and expresses the result via ok.
func (s *Server) testEgressProxy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GlobalProxy string  `json:"global_proxy"`
		ProbeURL    *string `json:"probe_url"` // omitted = saved address; empty string = default; non-empty = temporary override
		Resume      bool    `json:"resume"`    // manual settings probe may release paused_by_proxy tasks
	}
	// The request body holds just one address; cap it so nobody can stuff in a large payload.
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	// An empty body is equivalent to testing direct.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeErr(w, 400, err.Error())
		return
	}

	probes := s.m.egressProbes()
	if req.ProbeURL != nil {
		probes = defaultEgressProbes
		if u := strings.TrimSpace(*req.ProbeURL); u != "" {
			checked, err := validateProbeURL(u)
			if err != nil {
				writeErr(w, 400, err.Error())
				return
			}
			probes = []string{checked}
		}
	}

	// These three calls determine which path the agent actually takes.
	capture := s.m.TrafficEnabled() // traffic capture switch
	agentProxy := s.m.ProxyAddr()   // proxy address actually used by the agent
	agentCA := s.m.ProxyCACert()    // MITM CA path when capture is on; empty when off
	savedProxy := s.m.GlobalProxy() // saved global_proxy

	// Overall cap of 40s: each per-request Timeout only bounds one attempt, not the total; the frontend fetch has no timeout.
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	var proxyGuards map[string]proxyReconnectGuard
	if req.Resume {
		proxyGuards = s.snapshotProxyReconnectGuardsWithExhausted(false, true)
	}

	configuredProxy := strings.TrimSpace(req.GlobalProxy)
	if strings.Contains(configuredProxy, "***") || strings.Contains(configuredProxy, "******") {
		configuredProxy = s.m.GlobalProxy()
	}
	// When the form value != the saved value, (2) is still tested with the form value, but the agent uses the saved value -- this must be flagged.
	// Normalize before comparing: a trailing slash doesn't count as "unsaved".
	pending := normalizeProxy(configuredProxy) != normalizeProxy(savedProxy)
	rep := egressReport{
		Capture:    capture,
		Configured: maskSecrets(configuredProxy),
		AgentProxy: maskSecrets(agentProxy),
	}

	rep.Checks = append(rep.Checks, egressCheck{
		Key:    "direct",
		Label:  "(1) Direct IP (no proxy)",
		Result: s.runProxyProbe(ctx, "", "", probes, 10*time.Second),
	})

	if configuredProxy != "" {
		probeAddr, probeCA, viaMITM := egressTarget(configuredProxy, capture, pending, agentProxy, agentCA)
		timeout := 10 * time.Second
		if viaMITM {
			timeout = 15 * time.Second // one extra hop of TLS decryption + re-signing
		}
		rep.Checks = append(rep.Checks, egressCheck{
			Key:   "global",
			Label: "(2) Egress IP via global proxy",
			// Path is the address actually probed (8788 when via MITM); look at this when troubleshooting.
			Path:   maskSecrets(probeAddr),
			Result: s.runProxyProbe(ctx, probeAddr, probeCA, probes, timeout),
		})
	} else {
		skipReason := "The field is empty; no proxy is configured"
		skipCode := "no_proxy"
		if savedProxy != "" {
			// Saying "no proxy is configured" would contradict W1 ("Agent still uses xxx").
			skipReason = "The field is empty; the saved proxy is still active"
			skipCode = "saved_proxy_active"
		}
		rep.Checks = append(rep.Checks, egressCheck{
			Key:        "global",
			Label:      "(2) Egress IP via global proxy",
			Skipped:    true,
			SkipReason: skipReason,
			SkipCode:   skipCode,
			Result:     egressProbeResult{Probes: []egressAttempt{}},
		})
	}

	rep.OK = judgeEgress(rep)
	rep.Warnings = egressWarnings(rep, pending, savedProxy)
	rep.WarningDetails = egressWarningDetails(rep, pending, savedProxy)
	if req.Resume && rep.OK && !pending {
		// The navbar uses the same probe endpoint for display-only polling but
		// omits resume. Only an explicit settings-page test can release the
		// guarded paused_by_proxy tasks.
		s.proxyReconnectSuccessWithGuards(proxyGuards, nil)
	}
	writeJSON(w, 200, rep)
}

// normalizeProxy only normalizes the notation without validating; empty strings and parse failures are returned as-is.
func normalizeProxy(raw string) string {
	return strings.TrimRight(strings.TrimSpace(raw), "/")
}

// judgeEgress is based on (2); only when (2) is skipped does it look at (1). It must not be "success if any row succeeds".
func judgeEgress(rep egressReport) bool {
	for _, c := range rep.Checks {
		if c.Key == "global" && !c.Skipped {
			return c.Result.OK
		}
	}
	for _, c := range rep.Checks {
		if c.Key == "direct" {
			return c.Result.OK
		}
	}
	return false
}

// egressWarnings generates reminders for things "easy to miss when just looking at the numbers".
func egressWarnings(rep egressReport, pending bool, savedProxy string) []string {
	var out []string
	for _, notice := range egressWarningDetails(rep, pending, savedProxy) {
		out = append(out, notice.Message)
	}
	return out
}

func egressWarningDetails(rep egressReport, pending bool, savedProxy string) []productMessage {
	var out []productMessage
	add := func(code string, params map[string]any, message string) {
		out = append(out, productMessage{Code: code, Params: params, Message: message})
	}
	safeSavedProxy := maskSecrets(savedProxy)

	// W1 the agent uses the saved config; if not spelled out, "test passed" would be taken as "configured correctly".
	if pending {
		switch {
		case rep.Configured == "":
			add("pending_direct", map[string]any{"proxy": safeSavedProxy}, "This address has not been saved yet; the Agent still uses "+safeSavedProxy+". Saving it will switch to a direct connection.")
		case savedProxy == "":
			add("pending_proxy", nil, "This address has not been saved yet; the Agent still connects directly. "+
				"The results above are for the value in the field and take effect once saved.")
		default:
			add("pending_change", map[string]any{"proxy": safeSavedProxy}, "This address has not been saved yet; the Agent still uses "+safeSavedProxy+
				". The results above are for the value in the field and take effect once saved.")
		}
	}

	var directIP, proxyIP string
	proxyOK := false
	for _, c := range rep.Checks {
		switch c.Key {
		case "direct":
			directIP = c.Result.ExitIP
		case "global":
			if !c.Skipped {
				proxyIP = c.Result.ExitIP
				proxyOK = c.Result.OK
			}
		}
	}

	// W2 looks at the saved value; only warn when (2) passed -- if it didn't, "passing here doesn't mean..." doesn't apply.
	if !rep.Capture && proxyOK && strings.HasPrefix(strings.ToLower(savedProxy), "socks5") {
		add("socks_without_capture", nil, "Currently \"capture off + socks5\": this test uses a Go client (which always honors the proxy), "+
			"but the agent's tools may not -- curl works, python urllib will error out. "+
			"So passing here doesn't mean every tool can get through; for reliable behavior enable traffic capture (the MITM dials out itself).")
	}

	// W3 both rows are the same -> the proxy may not be in effect, or the other end just forwards transparently.
	if directIP != "" && proxyIP != "" && directIP == proxyIP {
		add("same_ip", map[string]any{"ip": directIP}, fmt.Sprintf("Direct and proxy connections have the same egress IP (%s): the proxy may not be in effect and is just forwarding transparently, "+
			"or the jump host and this machine sit behind the same NAT (so the egress is identical anyway). "+
			"To tell them apart: set an internal echo service as the \"custom IP probe service\" and check whether the source IP it sees becomes the jump host.", directIP))
	}

	// W4 likewise looks at the saved value, otherwise it would contradict W1.
	if rep.Capture && savedProxy == "" {
		add("capture_direct", nil, "Traffic capture is enabled but the global proxy is empty: capture only records traffic; egress is still a direct connection.")
	}

	// W5 127.0.0.1 inside a container refers to the container itself and cannot reach a proxy on the host.
	if isLoopbackProxy(rep.Configured) {
		add("loopback_proxy", nil, "The proxy address is a loopback address (127.0.0.1 / localhost). "+
			"If ARTEX runs in a container, 127.0.0.1 here refers to the container itself and cannot reach a proxy on the host; "+
			"use a reachable IP of the host instead (e.g. http://192.168.x.x:port).")
	}

	return out
}

func isLoopbackProxy(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}
