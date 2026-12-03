"use client";

import { CheckIcon } from "lucide-react";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { useLiveTranslation } from "@/i18n/use-live-translation";
import type { NotificationFilter } from "@/lib/types";

// asText / inputType are value helpers local to this file (tightly tied to control rendering), not placed in channel-fields.
import { type FieldDef, type FieldKind, SEVERITY_OPTIONS } from "./channel-fields";

// asText renders any config value as a string usable in an input.
// config comes from JSON, so values may be string / number / boolean / array / null;
// this only cares about "can it go into a text box"; buildConfig handles the actual serialization.
function asText(v: unknown): string {
  if (typeof v === "string") return v;
  if (v === null || v === undefined) return "";
  return String(v);
}

// inputType maps a field type to the input's type attribute.
function inputType(kind: FieldKind): "text" | "password" | "number" {
  if (kind === "password") return "password";
  if (kind === "number") return "number";
  return "text";
}

// ConfigField renders the control for a field definition.
//
// The only subtlety is masked fields: the input does **not** show the masked value itself, only a
// "Saved" hint. That way the UI has a single rule — text in the box was typed by the user,
// an empty box is an empty value. Putting "__masked__:…abc123" into the input would make users think it is placeholder
// text they must delete, making it easier to wipe credentials by accident.
export function ConfigField({
  def,
  value,
  isSecret,
  onChange,
}: {
  def: FieldDef;
  value: unknown;
  isSecret: boolean;
  onChange: (v: unknown) => void;
}) {
  const { t: translate } = useLiveTranslation();
  const help = def.help
    ? translate(def.help, {
        variables: "{{.Title}} {{.Batch}} {{.Count}} {{.HomeURL}} {{.SentAt}}",
        fields: ".Name/.VulnClass/.Severity/.Summary/.Assets/.DetailURL/.StatusLabel",
        jsonExample: "{{json .Xxx}}",
        rawExample: "{{.Xxx}}",
      })
    : undefined;
  const id = `n-cfg-${def.key}`;
  const raw = asText(value);
  // Masked value echoed by the backend: like "__masked__:…abc123", the tail is an identifying fragment of the original.
  const masked = isSecret && raw.startsWith("__masked__");
  const maskedTail = masked ? (raw.split("…")[1] ?? "") : "";

  if (def.kind === "switch") {
    return (
      <div className="flex items-center gap-2 text-sm">
        <Switch checked={value === true} onCheckedChange={onChange} aria-label={translate(def.label)} />
        {translate(def.label)}
        {help && <span className="text-muted-foreground">({help})</span>}
      </div>
    );
  }

  if (def.kind === "select") {
    return (
      <div className="grid gap-2">
        <Label>{translate(def.label)}</Label>
        <Select value={raw || def.options?.[0]?.value} onValueChange={onChange}>
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {(def.options ?? []).map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {translate(o.label)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    );
  }

  // Controls are dispatched by field type. An if-chain instead of nested ternaries, because there are four controls to distinguish
  // and three levels of ternaries already require stopping to count parentheses.
  function control() {
    if (def.kind === "textarea" || def.kind === "kv") {
      return (
        <Textarea
          id={id}
          className="font-mono"
          placeholder={def.placeholder}
          value={masked ? "" : raw}
          onChange={(e) => onChange(e.target.value)}
        />
      );
    }
    if (def.kind === "list") {
      return (
        <Input
          id={id}
          value={Array.isArray(value) ? (value as string[]).join(", ") : raw}
          onChange={(e) => onChange(e.target.value)}
          placeholder={def.placeholder}
        />
      );
    }
    return (
      <Input
        id={id}
        className={def.kind === "text" ? "font-mono" : ""}
        type={inputType(def.kind)}
        placeholder={def.placeholder}
        value={masked ? "" : raw}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  }

  const hint = masked ? (
    <p className="text-muted-foreground flex items-center gap-1 text-xs">
      <CheckIcon className="size-3" />
      {translate("notify.maskedHint", { tail: maskedTail ? translate("notify.maskedTail", { tail: maskedTail }) : "" })}
    </p>
  ) : (
    help && <p className="text-muted-foreground text-xs">{help}</p>
  );

  return (
    <div className="grid gap-2">
      <Label htmlFor={id}>{translate(def.label)}</Label>
      {control()}
      {hint}
    </div>
  );
}

// FilterSummary condenses the filter conditions into one line so the card shows what the channel pushes without expanding.
export function FilterSummary({ filter }: { filter: NotificationFilter }) {
  const { t: translate } = useLiveTranslation();
  const parts: string[] = [];
  if (filter.min_severity) {
    parts.push(translate(SEVERITY_OPTIONS.find((o) => o.value === filter.min_severity)?.label ?? filter.min_severity));
  }
  if (filter.vulnclass_include?.length)
    parts.push(translate("notify.includeWords", { count: filter.vulnclass_include.length }));
  if (filter.vulnclass_exclude?.length)
    parts.push(translate("notify.excludeWords", { count: filter.vulnclass_exclude.length }));
  if (filter.task_ids?.length) parts.push(translate("notify.tasks", { count: filter.task_ids.length }));
  if (filter.asset_ids?.length) parts.push(translate("notify.assets", { count: filter.asset_ids.length }));
  if (filter.on_status_change) parts.push(translate("notify.withStatusChanges"));
  if (parts.length === 0) {
    return <p className="text-muted-foreground text-sm">{translate("notify.allFindings")}</p>;
  }
  return <p className="text-muted-foreground text-sm">{parts.join(" · ")}</p>;
}
