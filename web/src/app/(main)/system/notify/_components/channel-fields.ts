// Channel field table and helpers for parsing config values.
//
// Kept apart from the page because this is **data**, not view: it describes which fields each channel has,
// which control each uses, and the two-way conversion between form text and config values (JSON).
// With this in its own file, adding a channel only touches this file, not the page.
// Display names and descriptions of channel types. They live in the frontend because they only affect copy; the backend does not need them.
export const KIND_LABEL: Record<string, string> = {
  dingtalk: "notify.kinds.dingtalk",
  feishu: "notify.kinds.feishu",
  wecom: "notify.kinds.wecom",
  webhook: "notify.kinds.webhook",
  telegram: "Telegram",
  email: "notify.kinds.email",
};

// Config field definitions per channel.
//
// A frontend field table is kept deliberately instead of having the backend ship a schema: the backend only does
// Validate (required/format), while the UI needs layout and control types — different concerns.
// The only coupling point is secret_keys — which fields render as password inputs comes from the backend,
// because only the channel implementation knows which values are credentials (for WeCom the whole Webhook is a credential,
// while for DingTalk only one secret is). A channel missing here only leaves the form blank when added,
// and never fails silently (hasFields below flags it).
export type FieldKind = "text" | "password" | "number" | "select" | "textarea" | "switch" | "kv" | "list";
export interface FieldDef {
  key: string;
  label: string;
  kind: FieldKind;
  placeholder?: string;
  help?: string;
  options?: { value: string; label: string }[];
}
export const CHANNEL_FIELDS: Record<string, FieldDef[]> = {
  dingtalk: [
    {
      key: "webhook",
      label: "notify.fields.webhook",
      kind: "text",
      placeholder: "https://oapi.dingtalk.com/robot/send?access_token=...",
    },
    {
      key: "secret",
      label: "notify.fields.signingSecret",
      kind: "password",
      help: "notify.fields.dingtalkSecretHelp",
    },
  ],
  feishu: [
    {
      key: "webhook",
      label: "notify.fields.webhook",
      kind: "text",
      placeholder: "https://open.feishu.cn/open-apis/bot/v2/hook/...",
    },
    {
      key: "secret",
      label: "notify.fields.verificationSecret",
      kind: "password",
      help: "notify.fields.feishuSecretHelp",
    },
  ],
  wecom: [
    {
      key: "webhook",
      label: "notify.fields.webhook",
      kind: "text",
      placeholder: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...",
    },
  ],
  webhook: [
    {
      key: "url",
      label: "notify.fields.targetUrl",
      kind: "text",
      placeholder: "https://your-endpoint.example.com/hook",
    },
    {
      key: "method",
      label: "notify.fields.method",
      kind: "select",
      options: [
        { value: "POST", label: "notify.fields.post" },
        { value: "PUT", label: "notify.fields.put" },
        { value: "PATCH", label: "notify.fields.patch" },
        { value: "GET", label: "notify.fields.get" },
      ],
    },
    { key: "headers", label: "notify.fields.headers", kind: "kv", help: "notify.fields.headersHelp" },
    {
      key: "body_template",
      label: "notify.fields.bodyTemplate",
      kind: "textarea",
      help: "notify.fields.bodyTemplateHelp",
    },
  ],
  telegram: [
    { key: "bot_token", label: "Bot Token", kind: "password", placeholder: "123456:ABC-DEF..." },
    { key: "chat_id", label: "Chat ID", kind: "text", placeholder: "-1001234567890" },
    {
      key: "base_url",
      label: "notify.fields.apiUrl",
      kind: "text",
      placeholder: "https://api.telegram.org",
      help: "notify.fields.apiUrlHelp",
    },
  ],
  email: [
    { key: "host", label: "notify.fields.smtpHost", kind: "text", placeholder: "smtp.example.com" },
    {
      key: "port",
      label: "notify.fields.port",
      kind: "number",
      placeholder: "587",
      help: "notify.fields.portHelp",
    },
    { key: "username", label: "notify.fields.username", kind: "text" },
    { key: "password", label: "notify.fields.password", kind: "password" },
    { key: "from", label: "notify.fields.from", kind: "text", placeholder: "artex@example.com" },
    { key: "to", label: "notify.fields.to", kind: "list", help: "notify.fields.toHelp" },
    { key: "tls", label: "notify.fields.tls", kind: "switch", help: "notify.fields.tlsHelp" },
  ],
};

export const SEVERITY_OPTIONS = [
  { value: "", label: "notify.severity.any" },
  { value: "low", label: "notify.severity.low" },
  { value: "medium", label: "notify.severity.medium" },
  { value: "high", label: "notify.severity.high" },
  { value: "critical", label: "notify.severity.critical" },
];

export type ChannelForm = {
  name: string;
  kind: string;
  mode: "realtime" | "digest";
  enabled: boolean;
  ratePerMin: string;
  config: Record<string, unknown>;
  minSeverity: string;
  includeText: string;
  excludeText: string;
  taskIDsText: string;
  assetIDsText: string;
  onStatusChange: boolean;
};

export const emptyForm = (kind: string): ChannelForm => ({
  name: "",
  kind,
  mode: "realtime",
  enabled: true,
  ratePerMin: "",
  config: {},
  minSeverity: "",
  includeText: "",
  excludeText: "",
  taskIDsText: "",
  assetIDsText: "",
  onStatusChange: false,
});

// parseKV parses a textarea of "one KEY=VALUE per line".
export function parseKV(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const line of text.split("\n")) {
    const t = line.trim();
    if (!t) continue;
    const i = t.indexOf("=");
    if (i > 0) out[t.slice(0, i).trim()] = t.slice(i + 1).trim();
  }
  return out;
}
// parseIDs parses a comma/whitespace-separated id list.
export function parseIDs(text: string): number[] {
  return text
    .split(/[\s,，]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .map((s) => Number(s))
    .filter((n) => Number.isFinite(n) && n > 0);
}
// parseKeywords parses a line/comma-separated keyword list (finding type names may contain spaces, so split on lines or commas).
export function parseKeywords(text: string): string[] {
  return text
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}
