# Jev / System One integration review

Review date: 2026-11-03. Protocol basis: TypeSafe's official `https://api.typesafe.ai/openapi.json` (OpenAPI 3.1.0, API schema 0.2.0).

## Requests and configuration

- Uses a Bearer API key, submitting `model`, `state` and named `questions` via `POST /v1/systemone`. The interception verdict uses a `choice` question with `allow / ask / deny` criteria.
- `GET /v1/models` returns `models[].name`, not OpenAI's `data[].id`. The model-management page can load the account's available models, with the default alias `jev-latest`.
- The base URL can be the service root, `/v1`, or the full `/v1/systemone` address; only HTTP(S) is accepted, and query parameters and fragments are not.
- Uses the dedicated proxy from the configuration; an empty proxy is a direct connection and does not inherit the process proxy environment. A Jev configuration can only be used for the interception judge, and cannot be set as the chat or task model.

## Verdicts and failure handling

- Validates the type of `answers.decision`, the verdict value, the required confidence, and the three probability fields. The confidence and probabilities must be finite numbers in 0–1; an invalid response enters the existing retry/failure policy and does not count as a valid allow result.
- A result below the configured threshold is escalated to manual approval; when the evidence is incomplete or truncated, a Jev `allow` is converted to `ask`.
- HTTP errors, malformed formats, and cancellations/timeouts are treated as call failures; production calls obey the judge's single-call timeout and retry configuration. The connection test and the model-list query have a 30-second limit.
- Accounting uses the official `usage.input_tokens / output_tokens`; the review record keeps the input and a configuration summary.

## Scope of validation

The automated tests cover the model list's native protocol, the proxy, URL normalization, a normal verdict, an abnormal response, low confidence, evidence truncation, usage, and the management-interface wiring; the frontend type check, the static export, and the existing frontend API regression tests are also included in release validation.

**No real Jev API key was used to call the production service.** The VM has no saved Jev profile, and the currently enabled judge is another model. The protocol and mock-service tests cannot prove the actual account's permissions, balance, service reachability, or the accuracy of the model's judgments; before going live, you should still save the Jev configuration and run the connection test and a business-sample acceptance.

This new version includes the Jev feature and the fixes above. The historical `v0.3.25` does not include the Jev integration; restoring the VM to that version does not deploy the Jev feature.
