import { useEffect, useRef, useState } from "react";
import {
  ArrowUpRight,
  Plus,
  Globe,
  LockKeyhole,
  Pencil,
  Play,
  Pause,
  Trash2,
  History,
  X,
  TriangleAlert,
  CircleCheck,
  Radio,
  ChevronRight,
  ChevronDown,
} from "lucide-react";
import type { Incident } from "./common";
import { Mark, Updates, date, lang, t, useQuery } from "./common";

type Monitor = {
  id: string;
  name: string;
  target: string;
  kind: string;
  public: number;
  active: number;
  interval_s: number;
};
type Check = { ts: number; ok: boolean; latency_ms: number; code: number; err: string };
type Panel = {
  admin: true;
  monitors: Monitor[] | null;
  checks: Record<string, Check>;
  open: Incident[] | null;
  closed: Incident[] | null;
  interval: number;
  notice: string;
  error: boolean;
};
type Editor =
  | { kind: "new" | "open" }
  | { kind: "edit" | "history" | "delete" | "visibility" | "toggle"; monitor: Monitor }
  | { kind: "close"; issue: Incident };
const filters = ["all", "public", "internal"] as const;
type Filter = (typeof filters)[number];

function visibility(m: Monitor) {
  return m.public ? (
    <span className="vis">
      <Globe />
      {t.public}
    </span>
  ) : (
    <span className="vis">
      <LockKeyhole />
      {t.internal}
    </span>
  );
}

function CheckHistory({ monitor }: { monitor: Monitor }) {
  const { data, error, retry } = useQuery<{ checks: Check[] }>(
    "/admin/monitors/" + encodeURIComponent(monitor.id) + "/checks?limit=30",
  );
  if (error)
    return (
      <p role="alert">
        {t.historyFailed} <button onClick={retry}>{t.retry}</button>
      </p>
    );
  if (!data) return <p role="status">{t.loading}</p>;
  if (!data.checks.length) return <p>{t.noChecks}</p>;
  return (
    <div className="check-history">
      {data.checks.map((c) => (
        <div key={c.ts}>
          <time>{date(c.ts)}</time>
          <b className={c.ok ? "success" : "warning"}>
            {c.ok ? t.ok : t.fail} {c.code || ""}
          </b>
          <span>{c.latency_ms} ms</span>
          {c.err && <small>{c.err}</small>}
        </div>
      ))}
    </div>
  );
}
function EditorDialog({
  editor: e,
  close,
  available,
  interval,
  query,
}: {
  editor: Editor;
  close: () => void;
  available: Monitor[];
  interval: number;
  query: string;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current!;
    dialog.showModal();
    return () => dialog.close();
  }, []);
  const m = "monitor" in e ? e.monitor : undefined;
  const [pub, change] = useState(!!m?.public);
  const [id, select] = useState(available[0]?.id);
  const [kind, setKind] = useState(m?.kind || "http");
  const creating = e.kind === "new" || e.kind === "edit";
  const title = {
    history: t.recentChecks,
    new: t.newMonitor,
    edit: t.editMonitor,
    delete: t.deleteMonitor,
    open: t.openIssue,
    close: t.closeIssue,
    visibility: m?.public ? t.hide : t.publish,
    toggle: m?.active ? t.pause : t.resume,
  }[e.kind];
  const route =
    e.kind === "close"
      ? "incidents/" + encodeURIComponent(e.issue.id) + "/close"
      : e.kind === "open"
        ? "incidents"
        : m
          ? "monitors/" + encodeURIComponent(m.id) + "/" + e.kind
          : "monitors";
  return (
    <dialog
      aria-labelledby="dialog-title"
      ref={ref}
      onClose={close}
      onClick={(ev) => {
        if (ev.target === ref.current) ref.current.close();
      }}
    >
      <div className="sheet">
        <header>
          <h2 id="dialog-title">{title}</h2>
          <button aria-label={t.close} onClick={() => ref.current?.close()}>
            <X />
          </button>
        </header>
        {m && !creating && (
          <strong className="selected-name">
            <Mark name={m.name} />
            {m.name}
          </strong>
        )}
        {e.kind === "history" ? (
          <CheckHistory monitor={e.monitor} />
        ) : (
          <form method="post" action={"/admin/ui/" + route + query}>
            {creating && (
              <>
                <label>
                  {t.name}
                  <input autoFocus name="name" maxLength={120} required defaultValue={m?.name} />
                </label>
                <div className="pair">
                  <label>
                    {t.kind}
                    <select name="kind" value={kind} onChange={(ev) => setKind(ev.target.value)}>
                      <option value="http">HTTP</option>
                      <option value="tcp">TCP</option>
                    </select>
                  </label>
                  <label>
                    {t.interval}
                    <input
                      type="number"
                      min={10}
                      max={3600}
                      name="interval_s"
                      required
                      defaultValue={m?.interval_s ?? interval}
                    />
                  </label>
                </div>
                <label>
                  {t.target}
                  <input
                    name="target"
                    required
                    maxLength={2048}
                    defaultValue={m?.target}
                    placeholder={kind === "http" ? "https://example.org/health" : "example.org:443"}
                  />
                </label>
                <label>
                  {t.visibility}
                  <select
                    name="public"
                    value={pub ? "1" : "0"}
                    onChange={(ev) => change(ev.target.value === "1")}
                  >
                    <option value="0">{t.internal}</option>
                    <option value="1">{t.public}</option>
                  </select>
                </label>
                <p>{pub ? t.publishHint : t.internalHint}</p>
              </>
            )}
            {e.kind === "visibility" && <p>{m?.public ? t.internalHint : t.publishHint}</p>}
            {e.kind === "delete" && <p>{t.deleteWarning}</p>}
            {e.kind === "close" && <p>{e.issue.title}</p>}
            {e.kind === "open" && (
              <>
                <label>
                  {t.monitor}
                  <select name="monitor_id" value={id} onChange={(ev) => select(ev.target.value)}>
                    {available.map((mon) => (
                      <option key={mon.id} value={mon.id}>
                        {mon.name} · {mon.public ? t.public : t.internal}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  {t.issueTitle}
                  <input required name="title" maxLength={200} />
                </label>
                <p>{available.find((mon) => mon.id === id)?.public ? t.publishHint : t.internalHint}</p>
              </>
            )}
            <footer>
              <button type="button" className="secondary" onClick={() => ref.current?.close()}>
                {t.cancel}
              </button>
              <button type="submit" className={e.kind === "delete" ? "danger" : "primary"}>
                {e.kind === "new" ? t.createMonitor : e.kind === "edit" ? t.save : title}
              </button>
            </footer>
          </form>
        )}
      </div>
    </dialog>
  );
}

function Actions({ m, edit }: { m: Monitor; edit: (e: Editor) => void }) {
  const items = [
    { kind: "edit", label: t.edit, Icon: Pencil },
    { kind: "history", label: t.recentChecks, Icon: History },
    { kind: "toggle", label: m.active ? t.pause : t.resume, Icon: m.active ? Pause : Play },
    { kind: "visibility", label: m.public ? t.hide : t.publish, Icon: m.public ? LockKeyhole : Globe },
    { kind: "delete", label: t.delete, Icon: Trash2 },
  ] as const;
  return (
    <div className="actions">
      {items.map(({ kind, label, Icon }) => (
        <button
          key={kind}
          aria-label={label + " · " + m.name}
          title={label}
          className={kind}
          onClick={() => edit({ kind, monitor: m })}
        >
          <Icon />
        </button>
      ))}
    </div>
  );
}

function CheckResult({ check: c, monitor: m }: { check?: Check; monitor: Monitor }) {
  if (!m.active) return <span className="muted">{t.paused}</span>;
  if (!c) return <span className="muted">{t.noChecks}</span>;
  return (
    <div className="check">
      <b className={c.ok ? "success" : "warning"}>
        {c.ok ? <CircleCheck /> : <TriangleAlert />}
        {c.code || (c.ok ? t.ok : t.fail)}
      </b>
      <span>{c.latency_ms} ms</span>
      <small>{date(c.ts)}</small>
    </div>
  );
}

export function Admin({ panel }: { panel: Panel }) {
  const url = new URL(location.href),
    params = url.searchParams;
  const [tab, changeTab] = useState(params.get("tab") === "incidents");
  const [view, filter] = useState<Filter>(filters.find((f) => f === params.get("visibility")) || "all");
  const [editor, edit] = useState<Editor>();
  const monitors = panel.monitors || [],
    issues = panel.open || [],
    closed = panel.closed || [];
  const items = (f: Filter) =>
    monitors.filter((m) => f === "all" || (f === "public" ? m.public : !m.public));
  const available = monitors.filter((m) => !issues.some((i) => i.monitor_id === m.id));
  const query = new URLSearchParams({
    lang,
    kc_theme: document.documentElement.dataset.theme || "system",
  });
  if (view !== "all") query.set("visibility", view);
  if (tab) query.set("tab", "incidents");
  const suffix = "?" + query;
  useEffect(() => {
    window.history.replaceState(null, "", location.pathname + suffix);
    for (const a of document.querySelectorAll<HTMLAnchorElement>(".kn-languages a,.kn-theme a")) {
      const to = new URL(a.href);
      if (tab) to.searchParams.set("tab", "incidents");
      else to.searchParams.delete("tab");
      if (view !== "all") to.searchParams.set("visibility", view);
      else to.searchParams.delete("visibility");
      a.href = to.href;
    }
  }, [suffix, view, tab]);
  return (
    <section className="admin-page">
      <header className="admin-head">
        <div>
          <span className="eyebrow">StatusDrop</span>
          <h1>{t.manage}</h1>
        </div>
        <a className="secondary" href={"/?lang=" + lang + "&kc_theme=" + query.get("kc_theme")}>
          {t.publicPage}
          <ArrowUpRight />
        </a>
      </header>
      <div className="sections" role="group" aria-label={t.manage}>
        <button onClick={() => changeTab(false)} aria-pressed={!tab}>
          <Radio />
          {t.monitors}
          <small>{monitors.length}</small>
        </button>
        <button data-incidents onClick={() => changeTab(true)} aria-pressed={tab}>
          <TriangleAlert />
          {t.incidents}
          <small className={issues.length ? "attention" : ""}>{issues.length}</small>
        </button>
      </div>
      {panel.notice && (
        <p className={"notice " + (panel.error ? "err" : "")} role={panel.error ? "alert" : "status"}>
          {panel.notice}
        </p>
      )}
      {!tab ? (
        <section className="panel management">
          <div className="bar">
            <div className="tabs" role="group" aria-label={t.visibility}>
              {filters.map((f) => (
                <button key={f} aria-pressed={view === f} onClick={() => filter(f)}>
                  {t[f]} <span>{items(f).length}</span>
                </button>
              ))}
            </div>
            <button className="primary" data-new-monitor onClick={() => edit({ kind: "new" })}>
              <Plus />
              {t.newMonitor}
            </button>
          </div>
          {!items(view).length ? (
            <div className="empty">
              <Radio />
              <p>{t.noMon}</p>
            </div>
          ) : (
            <>
              <div className="monitor headings" aria-hidden="true">
                <span>{t.monitor}</span>
                <span>{t.visibility}</span>
                <span>{t.latest}</span>
                <span>{t.actions}</span>
              </div>
              {items(view).map((m) => (
                <article key={m.id} className="monitor">
                  <div className="monitor-id">
                    <Mark name={m.name} />
                    <div className="identity">
                      <h2>{m.name}</h2>
                      <small title={m.target}>
                        {m.kind.toUpperCase()} · {m.interval_s} s · {m.target}
                      </small>
                    </div>
                  </div>
                  {visibility(m)}
                  <CheckResult monitor={m} check={panel.checks?.[m.id]} />
                  <Actions m={m} edit={edit} />
                </article>
              ))}
            </>
          )}
        </section>
      ) : (
        <section className="inc-admin">
          <header className="bar">
            <h2>{t.activeIssues}</h2>
            <button
              className="primary"
              disabled={!available.length}
              onClick={() => edit({ kind: "open" })}
            >
              <Plus />
              {t.openIssue}
            </button>
          </header>
          {!available.length && <p>{t.noChoice}</p>}
          {!issues.length && (
            <p className="panel empty">
              <CircleCheck />
              {t.noIssue}
            </p>
          )}
          {issues.map((issue) => {
            const m = monitors.find((s) => s.id === issue.monitor_id);
            return (
              <article className="panel entry" key={issue.id}>
                <header>
                  {m && (
                    <>
                      <Mark name={m.name} />
                      <strong>{m.name}</strong>
                      {visibility(m)}
                    </>
                  )}
                  <button className="secondary" onClick={() => edit({ kind: "close", issue })}>
                    <CircleCheck />
                    {t.closeIssue}
                  </button>
                </header>
                <h3>{issue.title}</h3>
                <Updates issue={issue} />
                <form
                  method="post"
                  action={"/admin/ui/incidents/" + encodeURIComponent(issue.id) + "/updates" + suffix}
                >
                  <input
                    name="message"
                    required
                    maxLength={500}
                    placeholder={t.note}
                    aria-label={t.note}
                  />
                  <button type="submit" className="secondary">
                    {t.addNote}
                  </button>
                </form>
              </article>
            );
          })}
          <h2>{t.closed}</h2>
          <div className="panel resolved">
            {!closed.length ? (
              <p>{t.noClosed}</p>
            ) : (
              closed.map((i) => (
                <details key={i.id}>
                  <summary>
                    <ChevronRight />
                    <ChevronDown />
                    <span>
                      {monitors.find((m) => m.id === i.monitor_id)?.name} · {i.title}
                    </span>
                    <small>{date(i.closed_at!)}</small>
                  </summary>
                  <Updates issue={i} />
                </details>
              ))
            )}
          </div>
        </section>
      )}
      {editor && (
        <EditorDialog
          editor={editor}
          close={() => edit(undefined)}
          available={available}
          interval={panel.interval}
          query={suffix}
        />
      )}
    </section>
  );
}
