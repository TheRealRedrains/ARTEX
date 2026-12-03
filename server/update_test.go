package server

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Autumn-27/artex/selfupdate"
)

// releaseCache is the layer that protects the GitHub quota: the unauthenticated API allows only 60 requests/hour/IP,
// and the top bar's "new version available" hint checks on every full page load. Once the cache breaks, a user opening
// a few tabs would exhaust the quota, and then a real update check would no longer get through.

func newTestCache(fetch func(context.Context, *http.Client) (*selfupdate.Release, error)) *releaseCache {
	return &releaseCache{fetch: fetch}
}

func TestReleaseCacheServesFromCache(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return &selfupdate.Release{TagName: "v0.3.8"}, nil
	})

	for range 5 {
		rel, err := c.get(t.Context(), nil, false, "")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if rel.TagName != "v0.3.8" {
			t.Fatalf("TagName = %q", rel.TagName)
		}
	}
	if calls != 1 {
		t.Errorf("5 lookups should hit the origin only once, got %d", calls)
	}
}

func TestReleaseCacheForceBypasses(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return &selfupdate.Release{TagName: "v0.3.8"}, nil
	})

	if _, err := c.get(t.Context(), nil, false, ""); err != nil {
		t.Fatal(err)
	}
	// When the user clicks "Check for updates" they must get a live result, otherwise a just-published release stays invisible until the cache expires.
	if _, err := c.get(t.Context(), nil, true, ""); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("force should bypass the cache, expected 2 origin hits, got %d", calls)
	}
}

func TestReleaseCacheExpiresAfterTTL(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return &selfupdate.Release{TagName: "v0.3.8"}, nil
	})

	if _, err := c.get(t.Context(), nil, false, ""); err != nil {
		t.Fatal(err)
	}
	// Move the stored time back to just past expiry to simulate the TTL running out.
	c.at = time.Now().Add(-releaseTTL - time.Second)
	if _, err := c.get(t.Context(), nil, false, ""); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("after the TTL expires it should hit the origin again, expected 2, got %d", calls)
	}
}

func TestReleaseCacheUsesShorterTTLForErrors(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return nil, errors.New("github unreachable")
	})

	if _, err := c.get(t.Context(), nil, false, ""); err == nil {
		t.Fatal("expected an error")
	}
	// Failures are cached briefly too, otherwise every page load waits for a timeout while GitHub is unreachable.
	if _, err := c.get(t.Context(), nil, false, ""); err == nil {
		t.Fatal("expected an error")
	}
	if calls != 1 {
		t.Errorf("errors should be cached briefly, expected 1 origin hit, got %d", calls)
	}

	// But the error TTL must be clearly shorter than the success TTL, so it self-heals quickly once the network recovers.
	if releaseErrTTL >= releaseTTL {
		t.Fatalf("error TTL (%v) must be shorter than success TTL (%v)", releaseErrTTL, releaseTTL)
	}
	c.at = time.Now().Add(-releaseErrTTL - time.Second)
	if _, err := c.get(t.Context(), nil, false, ""); err == nil {
		t.Fatal("expected an error")
	}
	if calls != 2 {
		t.Errorf("after the error TTL expires it should retry, expected 2, got %d", calls)
	}
}

func TestReleaseCacheDoesNotPoisonOnCallerCancel(t *testing.T) {
	good := &selfupdate.Release{TagName: "v0.3.8"}
	c := newTestCache(func(ctx context.Context, _ *http.Client) (*selfupdate.Release, error) {
		return good, nil
	})
	if _, err := c.get(t.Context(), nil, false, ""); err != nil {
		t.Fatal(err)
	}

	// A visitor closing the tab cancels the request. That says nothing about GitHub, so "cancelled" must never
	// be written to the cache -- otherwise every visitor for the next 30 minutes would get a baffling error.
	c.fetch = func(ctx context.Context, _ *http.Client) (*selfupdate.Release, error) {
		return nil, ctx.Err()
	}
	c.at = time.Now().Add(-releaseTTL - time.Second) // expire the cache to force an origin fetch

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.get(ctx, nil, false, ""); err == nil {
		t.Fatal("when the caller has cancelled, the error should be passed through to it")
	}

	// Key invariant: the cancelled call leaves no trace -- the cache does not contain the "cancelled" error,
	// and it still keeps the previous good result.
	if c.err != nil {
		t.Fatalf("a cancellation error should not be written to the cache, got %v", c.err)
	}
	if c.rel == nil || c.rel.TagName != "v0.3.8" {
		t.Fatalf("the cache should keep the previous good result, got %+v", c.rel)
	}

	// That cancellation produced no new data, so the next visitor should hit the origin again -- and get a normal result,
	// unaffected by the earlier cancellation.
	c.fetch = func(context.Context, *http.Client) (*selfupdate.Release, error) {
		return good, nil
	}
	rel, err := c.get(t.Context(), nil, false, "")
	if err != nil {
		t.Fatalf("a normal request after the cancellation should not fail: %v", err)
	}
	if rel == nil || rel.TagName != "v0.3.8" {
		t.Fatalf("should get a normal result, got %+v", rel)
	}
}

func TestReleaseCacheChangesWithNetwork(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("direct unavailable")
		}
		return &selfupdate.Release{TagName: "v0.3.21"}, nil
	})
	if _, err := c.get(t.Context(), nil, false, ""); err == nil {
		t.Fatal("expected direct error")
	}
	if _, err := c.get(t.Context(), nil, false, "http://localhost:7897"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.get(t.Context(), nil, false, "http://localhost:7897"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("same proxy should reuse cache; calls=%d", calls)
	}
	if _, err := c.get(t.Context(), nil, false, ""); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("switching back to direct must refetch; calls=%d", calls)
	}
}

func TestUpdateSettingsValidation(t *testing.T) {
	for _, tc := range []struct {
		proxy string
		valid bool
	}{
		{"", true}, {" http://127.0.0.1:7897 ", true}, {"localhost:7897", false},
	} {
		cfg := updateSettings{Proxy: tc.proxy}
		if err := cfg.validate(); (err == nil) != tc.valid {
			t.Errorf("validation: %v", err)
		}
	}
}
