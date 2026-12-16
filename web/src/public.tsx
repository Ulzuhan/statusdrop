import { useEffect, useRef, useState } from "react";
import {
  ArrowUpRight,
  ArrowLeft,
  ArrowRight,
  CircleCheck,
  CirclePause,
  CircleDashed,
  TriangleAlert,
  ChevronRight,
  Info,
  RefreshCw,
  Clock3,
  Activity,
} from "lucide-react";
import { Mark, Status, Updates, date, locale, number, percent, t, useQuery } from "./common";
import type { Incident, State } from "./common";

type Service = {
  id: string;
  name: string;
  kind: string;
  status: State;
  up_24h: number;
  down_24h: number;
  uptime_pct_24h: number | null;
  latency_p95_24h: number;
};
const missingRecentChecks = (m: Service) => m.status === "no_data" && m.up_24h + m.down_24h > 0;
type Board = { monitors: Service[]; incidents: Incident[]; time: number; title: string; admin?: false };
type Day = { day: string; up: number; down: number; uptime_pct: number | null };
type Series = { monitor_id: string; days: Day[] };
function short(d: Day) {
  return new Date(d.day + "T00:00:00Z").toLocaleDateString(locale, {
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });
}
function dayState(d: Day) {
  return !d.up && !d.down ? "no_data" : !d.down ? "allChecks" : d.up ? "someChecks" : "failedChecks";
}
function periodPct(days: Day[]) {
  let up = 0,
    down = 0;
  for (const d of days) {
    up += d.up;
    down += d.down;
  }
  return up + down ? (100 * up) / (up + down) : null;
}
function overview({ monitors, incidents }: Board) {
  if (incidents.length)
    return {
      headline: incidents.length > 1 ? t.titleIssues : t.titleIssue,
      tone: "incident",
      icon: "🔴",
    };
  if (!monitors.length) return { headline: t.titleEmpty, tone: "no_data", icon: "⚪" };
  if (monitors.every((m) => m.status === "paused"))
    return { headline: t.titlePaused, tone: "paused", icon: "⚪" };
  const good = monitors.filter((m) => m.status === "operational").length;
  if (!good && monitors.some(missingRecentChecks))
    return { headline: t.noRecent, tone: "no_data", icon: "⚪" };
  if (good !== monitors.length)
    return { headline: good ? t.titlePartial : t.titleNone, tone: "no_data", icon: "⚪" };
  return { headline: t.titleGood, tone: "operational", icon: "🟢" };
}

function Pulse({ tone }: { tone: string }) {
  const flat = tone === "no_data" || tone === "paused";
  const line = flat
    ? "M0 96 H460"
    : "M0 96 H80 L90 88 L100 106 L120 65 L133 133 L147 90 L155 96 H208 L220 82 L232 107 L252 20 L271 174 L294 58 L310 109 L324 86 L337 96 H381 L392 83 L407 107 L418 96 H460";
  return (
    <svg className="pulse" aria-hidden="true" viewBox="0 0 500 192" fill="none">
      <path
        d={line}
        stroke="currentColor"
        strokeWidth="10"
        opacity=".24"
        style={{ filter: "blur(6px)" }}
      />
      <path
        d={line}
        stroke="currentColor"
        strokeWidth="2.5"
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeDasharray={flat ? "6 8" : undefined}
      />
      <circle cx="460" cy="96" r="17" fill="currentColor" opacity=".13" />
      <circle cx="460" cy="96" r="6" fill="currentColor" />
    </svg>
  );
}

function Heading({
  board,
  refresh,
  busy,
  stale,
}: {
  board: Board;
  refresh: () => void;
  busy: boolean;
  stale: boolean;
}) {
  const { tone, headline, icon } = stale
    ? { tone: "no_data", headline: t.unconfirmed, icon: "⚪" }
    : overview(board);
  const Icon =
    tone === "operational"
      ? CircleCheck
      : tone === "incident"
        ? TriangleAlert
        : tone === "paused"
          ? CirclePause
          : CircleDashed;
  useEffect(() => {
    document.title = (board.incidents.length ? "🔴 " + t.titleIssue + " — " : "") + board.title;
    const favicon = document.querySelector<HTMLLinkElement>("link[rel=icon]");
    if (favicon)
      favicon.href =
        "data:image/svg+xml," +
        encodeURIComponent(
          '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><text y=".9em" font-size="90">' +
            icon +
            "</text></svg>",
        );
  }, [icon, board]);
  return (
    <section className={"hero " + tone}>
      <Pulse tone={tone} />
      <div className="eyebrow">{board.title === "StatusDrop" ? t.overview : board.title}</div>
      <h1 aria-live="polite">
        <Icon strokeWidth={2} />
        {headline}
      </h1>
      <div className="asof">
        <span>
          <Clock3 />
          {t.updated} {date(board.time, false)}
        </span>
        <button aria-label={t.refresh} title={t.refreshNote} onClick={refresh} disabled={busy}>
          <RefreshCw className={busy ? "spin" : ""} />
        </button>
      </div>
      {stale && (
        <p className="warning" role="alert">
          {t.stale}
        </p>
      )}
    </section>
  );
}
function ServiceRow({
  service,
  selected,
  period,
  version,
  select,
  onSeries,
}: {
  service: Service;
  selected: boolean;
  period: number;
  version: number;
  select: (day?: number) => void;
  onSeries: (history: { data?: Series; error?: boolean; retry: () => void }) => void;
}) {
  const { id, name, status } = service;
  const history = useQuery<Series>(
    "/api/monitors/" + encodeURIComponent(id) + "/uptime?days=" + period,
    version,
  );
  const { data, error } = history;
  useEffect(() => {
    if (selected) onSeries(history);
  }, [selected, data, error, period]);
  const list = data?.days || [];
  const [hover, setHover] = useState<number>();
  const pct = periodPct(list);
  return (
    <div className={"row" + (selected ? " selected" : "")}>
      <button
        type="button"
        onClick={() => select()}
        aria-pressed={selected}
        aria-controls="service-details"
        className="choose"
      >
        <Mark name={name} />
        <span className="identity">
          <strong>{name}</strong>
          <Status state={status} label={missingRecentChecks(service) ? t.noRecent : undefined} />
        </span>
        <span className="percentage">{data ? percent(pct) : "—"}</span>
        <ChevronRight className="chevron" />
        {!error && (
          <span
            className={"bars" + (!data ? " loading" : "")}
            aria-hidden="true"
            onPointerLeave={() => setHover(undefined)}
          >
            {list.map((d, i) => (
              <span
                key={d.day}
                className={dayState(d)}
                onPointerEnter={(e) => {
                  if (e.pointerType === "mouse") setHover(i);
                }}
                onClick={(event) => {
                  event.stopPropagation();
                  select(i);
                }}
              >
                {hover === i && (
                  <span
                    className={"tip " + (i < period / 3 ? "left" : i > (period * 2) / 3 ? "right" : "")}
                  >
                    {short(d)} · {percent(d.uptime_pct)}
                  </span>
                )}
              </span>
            ))}
          </span>
        )}
      </button>
      {error && (
        <button className="bars retry" onClick={history.retry}>
          {t.retry}
        </button>
      )}
    </div>
  );
}
type History = { data?: Series; error?: boolean; retry: () => void };
function Detail({
  service: m,
  history,
  period,
  day,
  pick,
}: {
  service: Service;
  history?: History;
  period: number;
  day?: number;
  pick: (i: number) => void;
}) {
  const days = history?.data?.days || [],
    index = Math.min(day ?? period - 1, period - 1);
  const d = days[index];
  const total = m.up_24h + m.down_24h;
  return (
    <aside className="panel detail" id="service-details" tabIndex={-1} aria-label={t.details}>
      <div className="detail-name">
        <Mark name={m.name} />
        <div className="identity">
          <h2>{m.name}</h2>
          <Status state={m.status} label={missingRecentChecks(m) ? t.noRecent : undefined} />
        </div>
        <button
          aria-label={t.services}
          className="back"
          onClick={() =>
            document.querySelector<HTMLButtonElement>('.choose[aria-pressed="true"]')?.focus()
          }
        >
          <ArrowLeft />
        </button>
      </div>
      <div className="numbers">
        <h3>{t.pastDay}</h3>
        <strong>{percent(m.uptime_pct_24h)}</strong>
        <span>{t.uptime}</span>
        {m.status === "paused" ? <p>{t.pauseHint}</p> : !total ? <p>{t.missingDay}</p> : null}
        <dl>
          <div>
            <dt>{t.checks}</dt>
            <dd>{number(total)}</dd>
          </div>
          <div>
            <dt>{t.failures}</dt>
            <dd>{number(m.down_24h)}</dd>
          </div>
          <div>
            <dt>
              {t.latency}{" "}
              <span tabIndex={0} className="hint">
                <Info size={14} />
                <span>{t.latencyHint}</span>
              </span>
            </dt>
            <dd>{m.latency_p95_24h >= 0 ? number(m.latency_p95_24h) + " ms" : "—"}</dd>
          </div>
        </dl>
      </div>
      <div className="day">
        <h3>{t.dayDetail}</h3>
        {history?.error ? (
          <p role="alert">
            {t.historyFailed}{" "}
            <button className="link" onClick={history.retry}>
              {t.retry}
            </button>
          </p>
        ) : !d ? (
          <p role="status">{t.loading}</p>
        ) : (
          <>
            <div className="step">
              <button aria-label={t.prevDay} disabled={!index} onClick={() => pick(index - 1)}>
                <ArrowLeft />
              </button>
              <span aria-live="polite">
                {short(d)} · {d.uptime_pct === null ? t.no_data : percent(d.uptime_pct)}
              </span>
              <button
                aria-label={t.nextDay}
                disabled={index === period - 1}
                onClick={() => pick(index + 1)}
              >
                <ArrowRight />
              </button>
            </div>
            <input
              type="range"
              aria-label={t.history}
              aria-valuetext={short(d) + " · " + t[dayState(d)]}
              min={0}
              max={period - 1}
              value={index}
              onChange={(e) => pick(+e.target.value)}
            />
            <div className="scale">
              <span>{short(days[0])}</span>
              <span>{t.today}</span>
            </div>
            <small>
              {d.up + d.down
                ? t.checks + " " + number(d.up + d.down) + " · " + t.failures + " " + number(d.down)
                : t.noDay}
            </small>
          </>
        )}
      </div>
      <a
        className="badge"
        href={"/badge/" + encodeURIComponent(m.id) + ".svg?days=" + period}
        target="_blank"
        rel="noopener noreferrer"
      >
        <Activity />
        {t.badge}
        <ArrowUpRight />
      </a>
    </aside>
  );
}

export function PublicBoard({ initial }: { initial: Board }) {
  const [board, set] = useState(initial),
    [busy, setBusy] = useState(false),
    [stale, setStale] = useState(false);
  const [start] = useState(() => new URLSearchParams(location.hash.slice(1)));
  const [period, change] = useState(
    () => [7, 30, 90].find((n) => String(n) === start.get("days")) ?? 30,
  );
  const [day, pick] = useState<number | undefined>(() => {
    const value = Number(start.get("day"));
    return start.has("day") && Number.isInteger(value) && value >= 0 && value < period
      ? value
      : undefined;
  });
  const [selected, choose] = useState(
    () =>
      initial.monitors.find((m) => m.id === start.get("service"))?.id ??
      initial.incidents[0]?.monitor_id,
  );
  const [revision, bump] = useState(0);
  const [history, setHistory] = useState<History>();
  const controller = useRef<AbortController | null>(null);
  const refresh = async () => {
    if (controller.current) return;
    const c = new AbortController();
    controller.current = c;
    const timer = setTimeout(() => c.abort(), 12000);
    setBusy(true);
    try {
      const r = await fetch("/api/status.json", { cache: "no-store", signal: c.signal });
      if (!r.ok) throw Error();
      const next = await r.json();
      if (!Array.isArray(next.monitors) || !Array.isArray(next.incidents)) throw Error();
      set((old) => ({ ...old, ...next, time: Math.floor(Date.now() / 1000) }));
      setStale(false);
      bump((n) => n + 1);
    } catch {
      setStale(true);
    } finally {
      clearTimeout(timer);
      setBusy(false);
      controller.current = null;
    }
  };
  useEffect(() => {
    const update = () => {
      if (!document.hidden) void refresh();
    };
    const timer = setInterval(update, 60000);
    document.addEventListener("visibilitychange", update);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", update);
      controller.current?.abort();
    };
  }, []);
  const { monitors, incidents } = board;
  const current = monitors.find((m) => m.id === selected) ?? monitors[0];
  // Carry the selection across a language or theme switch, without sending it to the server.
  useEffect(() => {
    const view = new URLSearchParams();
    if (period !== 30) view.set("days", String(period));
    if (current && current.id === selected) view.set("service", current.id);
    if (day !== undefined) view.set("day", String(day));
    for (const a of document.querySelectorAll<HTMLAnchorElement>(".kn-languages a,.kn-theme a"))
      a.hash = view.toString();
  }, [period, day, current?.id, selected]);
  function select(id: string, i?: number) {
    choose(id);
    pick(i);
    if (matchMedia("(max-width: 900px)").matches) {
      requestAnimationFrame(() => {
        const area = document.getElementById("service-details");
        area?.focus({ preventScroll: true });
        area?.scrollIntoView({ block: "nearest" });
      });
    }
  }
  return (
    <>
      <Heading board={board} refresh={refresh} busy={busy} stale={stale} />
      {!!incidents.length && (
        <section className="issues" aria-label={t.activeIssues}>
          {incidents.map((a) => (
            <article key={a.id}>
              <h2>
                <TriangleAlert />
                {monitors.find((m) => m.id === a.monitor_id)?.name} · {a.title}
              </h2>
              <Updates issue={a} />
            </article>
          ))}
        </section>
      )}
      {!current ? (
        <div className="panel empty">
          <Activity />
          <h2>{t.empty}</h2>
          <p>{t.emptyHint}</p>
        </div>
      ) : (
        <div className="desk">
          <section className="panel service-list" aria-label={t.monitored}>
            <div className="bar">
              <h2>
                {t.services} <small>{monitors.length}</small>
              </h2>
              <div className="tabs" role="group" aria-label={t.period}>
                {[7, 30, 90].map((n) => (
                  <button
                    key={n}
                    aria-pressed={period === n}
                    onClick={() => {
                      change(n);
                      pick(undefined);
                    }}
                  >
                    {n} {t.days}
                  </button>
                ))}
              </div>
            </div>
            {monitors.map((m) => (
              <ServiceRow
                key={m.id}
                service={m}
                selected={current.id === m.id}
                period={period}
                version={revision}
                select={(i) => select(m.id, i)}
                onSeries={setHistory}
              />
            ))}
            <div className="legend">
              {(["allChecks", "someChecks", "failedChecks", "no_data"] as const).map((k) => (
                <span key={k} className={k}>
                  {t[k]}
                </span>
              ))}
            </div>
          </section>
          <Detail
            service={current}
            history={
              history?.data &&
              (history.data.monitor_id !== current.id || history.data.days.length !== period)
                ? undefined
                : history
            }
            day={day}
            period={period}
            pick={pick}
          />
        </div>
      )}
    </>
  );
}
