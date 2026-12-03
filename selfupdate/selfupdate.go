// Package selfupdate implements ARTEX's one-click in-page update: it fetches the new
// binary from a GitHub Release, verifies and stages it, and swaps it in atomically at the next startup.
//
// Division of labor (see start.sh / start.bat):
//
//	Startup script = a dumb supervisor loop that only decides, from the exit code, whether to relaunch the process after it exits
//	This package   = all of the error-prone logic (download / SHA256 verification / smoke test / swap / rollback on failure)
//
// The swap lives in Go rather than in the scripts because sha256 verification and the smoke test would need two
// implementations for sh and bat (sha256sum / shasum / certutil), and this is exactly the step that must not go wrong: swap in a
// binary that cannot run and the supervisor will faithfully keep relaunching it, leaving the user to rescue the machine by hand.
//
// A complete upgrade goes through three process starts:
//
//  1. Old server receives /api/update/apply -> download and verify -> stage artex.new -> exit 75
//  2. Script relaunches the old version -> Bootstrap finds artex.new -> verify + smoke test -> swap -> exit 75
//  3. Script relaunches, now running the new version -> Bootstrap records an attempt -> clears the marker after a successful start
//
// Any failure falls back to the old version: in step 2, failed verification deletes the staged binary and keeps the old version running; in step 3,
// failing to survive until the marker is cleared 3 times in a row (crashing on start) automatically swaps artex.old back in.
package selfupdate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ExitRestart is the "please relaunch me" exit code for the supervisor (EX_TEMPFAIL). When the startup script sees it,
// it reruns immediately without counting toward crash backoff. 0 means the user stopped normally (the script exits its loop); anything else is treated as a crash.
const ExitRestart = 75

// maxAttempts is the number of startup attempts allowed after a swap. Each start of the new version increments the counter;
// surviving settleDelay clears the marker. Crashing maxAttempts times in a row means the new version cannot start, so it is rolled back automatically.
const maxAttempts = 3

// Paths lists every file involved in an upgrade, all located in the **directory containing the executable**.
// CWD is deliberately not used: when running as a service the working directory may be / or anything else, and using CWD would put the staged binary
// somewhere else, breaking the swap logic outright.
type Paths struct {
	Dir     string // directory containing the executable
	Current string // currently running binary      artex      / artex.exe
	New     string // staged new version            artex.new  / artex.new.exe
	Sum     string // sha256 of new version (hex)   artex.new.sha256 / artex.new.exe.sha256
	Old     string // old version backed up on swap artex.old  / artex.old.exe
	Marker  string // upgrade state marker          artex.upgrade.json
}

// ResolvePaths derives all upgrade paths from the current executable.
//
// On Windows, .new/.old must also keep the .exe suffix, otherwise the smoke test and execution after the swap both fail,
// so the suffix is stripped first and re-appended, keeping naming symmetric on both platforms.
func ResolvePaths() (Paths, error) {
	exe, err := os.Executable()
	if err != nil {
		return Paths{}, fmt.Errorf("locate executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	name := filepath.Base(exe)
	ext := filepath.Ext(name) // ".exe" on Windows, usually empty on Unix
	stem := strings.TrimSuffix(name, ext)

	join := func(suffix string) string { return filepath.Join(dir, stem+suffix+ext) }
	return Paths{
		Dir:     dir,
		Current: exe,
		New:     join(".new"),
		Sum:     join(".new") + ".sha256",
		Old:     join(".old"),
		Marker:  filepath.Join(dir, stem+".upgrade.json"),
	}, nil
}

// marker records the progress of a swap and is used to trigger automatic rollback if the new version cannot start.
type marker struct {
	From     string `json:"from"`     // version before the upgrade
	To       string `json:"to"`       // target version
	Attempts int    `json:"attempts"` // startup attempts made since the swap
	StagedAt int64  `json:"staged_at"`
}

func readMarker(path string) (marker, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return marker{}, false
	}
	var m marker
	if json.Unmarshal(b, &m) != nil {
		return marker{}, false
	}
	return m, true
}

func writeMarker(path string, m marker) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// cleanStaged removes the staged files. Successful swaps, failed verification and user cancellation all go through it, so a leftover
// artex.new is not retried at the next startup.
func cleanStaged(p Paths) {
	_ = os.Remove(p.New)
	_ = os.Remove(p.Sum)
}

// CompareVersions compares two version strings, returning -1/0/1 (a<b / a==b / a>b).
// ok=false means at least one side is not a comparable version (e.g. "dev" for local development builds or
// "0.3.7-2-gabc1234-dirty" from git describe); the caller should then disable one-click update,
// otherwise a development build would be "upgraded" to a release, overwriting uncommitted changes.
func CompareVersions(a, b string) (int, bool) {
	av, aok := parseVersion(a)
	bv, bok := parseVersion(b)
	if !aok || !bok {
		return 0, false
	}
	for i := range 3 {
		if av[i] != bv[i] {
			if av[i] < bv[i] {
				return -1, true
			}
			return 1, true
		}
	}
	return 0, true
}

// parseVersion parses a version of the form "v0.3.7" / "0.3.7" into [3]int.
//
// Only clean three-part versions are accepted: for non-tag builds build.sh uses git describe to produce
// suffixed versions like "0.3.7-2-gabc1234"; these must be judged incomparable rather than treated as
// 0.3.7, otherwise development builds would be misjudged as "already up to date" or overwritten by a release.
func parseVersion(s string) ([3]int, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return [3]int{}, false
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// InDocker reports whether the process runs in a container. In Docker the swap writes to the container's writable layer,
// and recreating the container with `docker compose up -d` reverts to the image's bundled version. That is expected
// (the user is pulling a new image at that point anyway), but the frontend needs to know so it can explain it clearly.
func InDocker() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	b, err := os.ReadFile("/proc/1/cgroup")
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "docker") || strings.Contains(s, "containerd")
}
