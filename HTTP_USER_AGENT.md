# HTTP Request Identity Audit

This audit covers the repository's Go HTTP requests, the Python / JavaScript scripts, the install scripts, the frontend examples, and the WebFetch / WebSearch implementation of norma v0.4.3 that is actually used. The scope includes case variants of the User-Agent, request-header construction, proxy forwarding, redirects, and direct-connection retries after a proxy failure.

## Addressed

| Channel | Result and handling |
|---|---|
| Built-in WebFetch | The SDK hard-codes `norma/0.4` on the initial request and on retries. worker, planner, main and chat use a local adapter through the unified session entry point; the SDK's tool schema, permissions, static-resource limits, proxy, CA verification, and HTML / RECON output are preserved. |
| Asset auto-enrichment | Removed `artex-enrich/1.0`; HTTP probing uses the unified policy. |
| Egress connectivity probe | Additionally found `artex-egress-probe/1.0`, now removed and wired into the unified policy. |
| Static harvest / same-origin spider templates | Removed `spa-api-recon` / `spa-api-recon spider` to stop urllib from filling in its own default UA; the entry point, downloads, redirects and retries reuse the same configuration. |
| Custom HTTP tools | Previously had no ARTEX-specific UA, but Go filled in a default value when none was set. They now use the unified policy, with explicit template headers taking priority. |
| Request repeater | Previously had no ARTEX-specific UA. It now uses the unified policy; explicit user headers (including empty values) take priority, preserving the ability to configure the original request. |
| Recording proxy | When forwarding a request with a missing UA, Go would add a default client identity. Explicit-omission semantics are now preserved, and the internal empty header used to suppress the default is not shown in recordings. A random or fixed UA already chosen by the client is kept. |
| GitHub self-update | Additionally found two `artex-selfupdate` identifiers shared by the version query, the checksum download and the release-package download. All removed; like the other requests they now use a random browser sample or an explicitly configured non-empty UA, with no default ARTEX name. |
| Frontend mock | `ARTEX-worker/1.0` was only example HTTP text and never issues a request; the line was deleted to avoid confusion. |

## Configuration

The default is a random UA-pool scheme: Go and the two independent Python templates embed the same 20 complete browser UA samples, covering the standard desktop formats of Chrome / Edge / Firefox / Safari. A complete sample is selected at random, repeats are allowed, no random version is spliced in, and no AI service is called.

On 2026-11-11 the samples were verified and updated to use the standard formats of recent stable versions of mainstream browsers:

| Browser | Version | Platform | Count |
|---|---|---|---|
| Chrome | 154 / 155 / 156 / 157 | Windows / macOS / Linux | 12 |
| Edge | 156 / 157 | Windows / macOS | 4 |
| Firefox | 159 | Windows / macOS / Linux | 3 |
| Safari | 27.1 | macOS | 1 |

The normal UA-reduction fields of these browsers are kept (such as Chrome's `0.0.0` and the frozen macOS version); no tool name, random device model, extension marker or custom suffix is added. "Common" refers to the standard UA format of mainstream browsers; it does not mean that the usage share of these 20 entries on target sites has been measured. The browser type and version can still be read from the UA.

Format and version references:

- [Chromium UA Reduction](https://www.chromium.org/updates/ua-reduction/)
- [Chrome stable release notes](https://chromereleases.googleblog.com/search/label/Stable%20updates)
- [Edge UA format](https://learn.microsoft.com/en-us/microsoft-edge/web-platform/user-agent-guidance)
- [Edge stable release notes](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-relnote-stable-channel)
- [Firefox UA format](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/User-Agent/Firefox)
- [Firefox 159 release notes](https://www.firefox.com/en-US/firefox/159.0/releasenotes/)
- [Safari 27.1 release notes](https://developer.apple.com/documentation/safari-release-notes/safari-27_1-release-notes)

- Go selects once per logical HTTP request; WebFetch re-selects on each tool call, and redirects, proxy requests and direct-connection retries after a failure reuse the same value.
- Python scripts select once per run, with the entry point, concurrent resource downloads and retries reusing the same value; a standalone `fetch()` call selects separately each time.
- A non-empty, valid `ARTEX_HTTP_USER_AGENT` overrides the random value; an empty, whitespace-only or invalid value falls back to the random pool. Go uses the system cryptographic random source; if that source errors, it keeps the first non-empty valid sample in the pool.
- Python's `--user-agent VALUE` takes priority over the environment variable, and `--user-agent ''` still omits the header explicitly; a UA explicitly supplied to the custom HTTP tool / repeater (including an empty value) likewise takes priority, preserving control over the original request.
- A fixed value accepts only printable ASCII and is trimmed of leading/trailing whitespace; control characters and non-ASCII values fall back to the random pool to prevent header injection.

The Go service uses the new configuration after a restart; under Docker, rebuild the container after setting `.env`. When Python templates are run directly they inherit the environment variable of the same name. The agent OPSEC guidance has been synced to avoid a clash between the old guidance and the platform's random policy; on anomalies such as rate limiting the agent still stops rather than continuing the current direction by switching UA.

UA randomization does not simultaneously change TLS, cookies or other browser fingerprints, and cannot guarantee that the client is unidentifiable; a third-party egress proxy may also rewrite the request headers again.

## Other channels and boundaries examined

| Channel | Result |
|---|---|
| SDK web search | norma's DDGS backend contains a fixed Firefox 128 browser UA with no ARTEX / norma name; it is sent only to the search service, is a compatibility policy of the dependency, was not changed, and is not controlled by this environment variable. No ARTEX-specific UA was found in the Brave / Tavily or DeepSeek searches. |
| Browser automation / runtime_harvest.js | Follows the browser's request headers; runtime forwarding copies the captured headers and has no hard-coded ARTEX UA. |
| LLM requests / model listing / JEV | No hard-coded ARTEX UA found; there may still be HTTP libraries, SDKs, service protocols and user-defined identities, which are not subject to the target-traffic configuration. |
| MCP HTTP / SSE | No ARTEX UA found; explicit custom headers are preserved. The init protocol body still carries `clientInfo.name = artex`, which is the protocol's self-reported identity to the user-configured MCP service and is not changed here. |
| Webhook / notifications | No hard-coded ARTEX UA found; user-defined headers and client default behavior are preserved. |
| Install scripts | No ARTEX UA found; the curl that fetches the Docker install script still uses its native identity. External commands and user-built scripts are not taken over by this policy. |
| phpfinger | Its source is not included in the repository, so its default cannot be verified; it must be configured via `--user-agent` in that standalone tool. |

The `X-Artex-Auth` header in server responses is still used by the frontend to detect the Basic Auth unauthenticated state; it is part of the site's own response protocol to visitors and is not a request header sent to target sites. This protocol is unchanged here, and no promise is made to eliminate server page, API, TLS or other traffic fingerprints.

## Regression verification

- Go: checked the real on-the-wire HTTP headers, random-sample selection / fixed-value override / explicit empty value, proxy and direct-connection retry after failure, redirects, CA trust, static-resource limits, HTML / RECON parsing, agent session registration, custom-tool / repeater override, and the self-update version query, download and proxy recording.
- Python: a local HTTP server verified the default random / environment variable / CLI override / explicit empty value, invalid header values, redirects, cookie retention and artifact generation; no real target is accessed.

Local commands:

```sh
go test ./internal/httpidentity ./internal/webfetch ./enrich ./agent ./selfupdate ./traffic
go test ./server -run 'TestProbe|TestRepeater|TestRunHTTPTool|TestHTTPTool|TestTargetHTTPIdentity' -count=1
go test -race ./internal/httpidentity ./internal/webfetch ./enrich ./traffic
python3 -m unittest discover -s skills/api-recon/scripts -p 'test_*.py' -v
```

The above targeted regressions, the Go race check and the three Python test modules all pass. After the pool was expanded, the regression also checks that there are exactly 20 unique samples, that selection is per-item, and that the samples are consistent across Go and the two Python templates.

On 2026-11-11, using the project-provided local PostgreSQL, `go test ./... -count=1 -p 1 -timeout 180s` was run against a freshly created, isolated test database that was deleted afterward. The full suite did not pass completely:

- `agent`'s `TestGraphOverviewExpandsAssociatedCompanyScope` and `TestCaptureApprovalLifecycle`, and `db`'s `TestInterceptApprovalFilters` and `TestSideTaskArchiveVersions`, failed; the same failures reproduced in an isolated checkout of the original commit `17c2fc5` and in another freshly created test database.
- On the first run, 3 `server` cases reported `directory not empty` during temp-directory cleanup — `TestInheritedActivityDetailAndRelationDeletion`, `TestTaskMetadataPatchReturnsRenameAndPin` and `TestTaskMetadataPatchGlobalAssetSharing` — which are not UA-assertion failures. On a second run of the full `server` suite in a freshly created isolated database these 3 passed, but `TestCoreTaskLifecyclePG` reported `expected goal nodes seeded, got 0`. The full `server` suite of the original commit passes; after the changes the full `server` suite still did not come back fully green.
