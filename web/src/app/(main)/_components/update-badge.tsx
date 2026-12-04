"use client";

import * as React from "react";

import Link from "next/link";

import { ArrowUpCircleIcon } from "lucide-react";
import { useTranslation } from "react-i18next";

import { api } from "@/lib/api";

/**
 * "New version available" hint in the top bar: checked once on full page load; when an update exists it lights up next to the version number,
 * and clicking it goes straight to the "Version & updates" card on the settings page.
 *
 * The backend caches the GitHub lookup for 30 minutes, so checking on every mount is safe
 * — unauthenticated GitHub API calls are limited to 60/hour/IP; without that cache, opening a few tabs
 * would exhaust the quota, and then an actual update check would fail.
 *
 * Failures are always silent: the top bar is not the place for errors; the reason shows when the user clicks "Check for updates" in settings.
 */
export function UpdateBadge() {
  const { t } = useTranslation();
  const [latest, setLatest] = React.useState("");

  React.useEffect(() => {
    let alive = true;
    api
      .checkUpdate()
      .then((r) => {
        // has_update already includes the "version numbers are comparable" check, so dev builds never show this hint.
        if (alive && r.has_update && r.latest) setLatest(r.latest.replace(/^v(?=\d)/, ""));
      })
      .catch(() => {
        // Silent: no network / GitHub rate limiting should not pop errors in the top bar.
      });
    return () => {
      alive = false;
    };
  }, []);

  if (!latest) return null;

  return (
    <Link
      href="/system/settings"
      title={t("update.hint", { version: latest })}
      className="inline-flex items-center gap-1.5 rounded-full bg-primary px-2.5 py-1 font-medium text-primary-foreground text-xs transition-opacity hover:opacity-90"
    >
      {/* Pulsing dot: the top bar is crowded and plain text is easy to miss; the animation makes it visible at a glance. */}
      <span className="relative flex size-1.5">
        <span className="absolute inline-flex size-full animate-ping rounded-full bg-primary-foreground opacity-75" />
        <span className="relative inline-flex size-1.5 rounded-full bg-primary-foreground" />
      </span>
      <ArrowUpCircleIcon className="size-3.5" />
      <span className="hidden sm:inline">
        {t("update.available")} {latest}
      </span>
      <span className="sm:hidden">{t("update.available")}</span>
    </Link>
  );
}
