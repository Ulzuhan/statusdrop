import { useEffect, useState } from "react";
import { Server, CircleCheck, CirclePause, CircleDashed, TriangleAlert, UserRound } from "lucide-react";
import messages from "../../internal/handlers/assets/messages.json";

export const lang = document.documentElement.lang as keyof typeof messages;
export const t = messages[lang];
export const locale = { en: "en-GB", es: "es-ES", fr: "fr-FR", de: "de-DE" }[lang];
export const percent = (v: number | null) =>
  v == null
    ? "—"
    : (v / 100).toLocaleString(locale, {
        style: "percent",
        minimumFractionDigits: 2,
        maximumFractionDigits: 2,
      });
export const number = (n: number) => n.toLocaleString(locale);
export function date(ts: number, day = true) {
  return (
    new Date(ts * 1000).toLocaleString(locale, {
      day: day ? "numeric" : undefined,
      month: day ? "short" : undefined,
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
      timeZone: "UTC",
    }) + " UTC"
  );
}

export type Incident = {
  id: string;
  monitor_id: string;
  title: string;
  opened_at: number;
  closed_at: number | null;
  updates: string;
};
export function notes(issue: Incident): { ts: number; message: string }[] {
  try {
    const o = JSON.parse(issue.updates);
    return Array.isArray(o) ? o : [];
  } catch {
    return [];
  }
}
export function Updates({ issue }: { issue: Incident }) {
  return (
    <ol className="notes">
      {notes(issue)
        .reverse()
        .map((u, i) => (
          <li key={i}>
            <time dateTime={new Date(u.ts * 1000).toISOString()}>{date(u.ts)}</time>
            {u.message}
          </li>
        ))}
      <li>
        <time dateTime={new Date(issue.opened_at * 1000).toISOString()}>{date(issue.opened_at)}</time>
        {t.opened}
      </li>
    </ol>
  );
}

export type State = "operational" | "incident" | "paused" | "no_data";
export function Status({ state, label }: { state: State; label?: string }) {
  const Icon = {
    operational: CircleCheck,
    incident: TriangleAlert,
    paused: CirclePause,
    no_data: CircleDashed,
  }[state];
  return (
    <span className={"status " + state}>
      <Icon size={15} />
      {label ?? t[state]}
    </span>
  );
}

const glyphs: Record<string, string> = {
  docdrop: "docdrop",
  secretdrop: "secretdrop",
  linkup: "linkup",
  qrforge: "qr-forge",
  pixelforge: "pixelforge",
  trippanel: "trippanel",
  tabup: "tabup",
  kaicorpaccount: "account",
  account: "account",
  statusdrop: "statusdrop",
};
export function Mark({ name }: { name: string }) {
  const id = glyphs[name.toLowerCase().replace(/[ -]/g, "")];
  return (
    <span aria-hidden="true" className={"mark " + (id || "generic")}>
      {!id ? (
        <Server />
      ) : id === "trippanel" ? (
        "T"
      ) : id === "account" ? (
        <UserRound />
      ) : (
        <svg width="20" height="20">
          <use href={"/static/kc/icons-v1.svg#" + id} />
        </svg>
      )}
    </span>
  );
}

export function useQuery<T>(url: string, version = 0) {
  const [result, set] = useState<{ url: string; data?: T; error?: boolean }>({ url: "" });
  const [attempt, retry] = useState(0);
  useEffect(() => {
    if (!url) return;
    const controller = new AbortController();
    let alive = true;
    const timer = setTimeout(() => controller.abort(), 12000);
    set((old) => (old.url === url && old.data ? old : { url }));
    fetch(url, { signal: controller.signal })
      .then((r) => {
        if (!r.ok) throw Error();
        return r.json();
      })
      .then((data) => {
        if (alive) set({ url, data });
      })
      .catch(() => {
        if (alive) set({ url, error: true });
      })
      .finally(() => clearTimeout(timer));
    return () => {
      alive = false;
      clearTimeout(timer);
      controller.abort();
    };
  }, [url, attempt, version]);
  return {
    data: result.url === url ? result.data : undefined,
    error: result.url === url && result.error,
    retry: () => retry((v) => v + 1),
  };
}
