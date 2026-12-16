import { monitorState as state, coverage, intervals, monitorTarget } from './monitors.js'
import { Domains } from './domains/panel.jsx'
import { translator as domainText } from './domains/copy.js'
import { PageEditor, PublicPage } from './design/editor.jsx'
import { artwork } from './design/art.js'
import { translator } from './design/copy.js'
import { useEffect, useState, useRef, useId } from 'react'
import { createRoot } from 'react-dom/client'
import {
  UserRound,
  Bell,
  MailCheck,
  Inbox,
  Rss,
  PlusCircle,
  Activity,
  ChevronDown,
  ChevronRight,
  ChevronsUpDown,
  Globe,
  LockKeyhole,
  ArrowUpRight,
  ArrowRight,
  Radio,
  LayoutDashboard,
  TriangleAlert,
  PanelTop,
  Users,
  Plus,
  Sun,
  Moon,
  Menu,
  X,
  Check,
  Search,
  Info,
  Clock3,
  Braces,
  CloudUpload,
  Film,
  KeyRound,
  DatabaseBackup,
  Globe2,
  Link2,
  Pencil,
  Pause,
  Play,
  ShieldCheck,
  CircleCheck,
  LogOut,
} from 'lucide-react'
import { dict, languages } from './copy.mjs'

import { createPortal } from 'react-dom'

import { AlertCenter, EmailGallery, ReaderFlow, MaintenanceNotice } from './alerts.jsx'

function useHash() {
  const [hash, set] = useState(location.hash)
  useEffect(() => {
    const change = () => set(location.hash)
    window.addEventListener('hashchange', change)
    return () => window.removeEventListener('hashchange', change)
  }, [])
  return hash.split('/').slice(1)
}
const nav = [
  ['resumen', 'overview', LayoutDashboard],
  ['monitores', 'monitors', Radio],
  ['incidencias', 'issues', TriangleAlert],
  ['alertas', 'notices', Bell],
  ['paginas', 'pages', PanelTop],
  ['equipo', 'team', Users],
]
const previews = [
  ['public', 'publicPage', Globe],
  ['team', 'privatePage', LockKeyhole],
]
const titles = ['Español', 'English', 'Français', 'Deutsch']
const cx = (...args) => args.filter(Boolean).join(' ')
function Mark({ className = '' }) {
  const id = useId()
  return (
    <svg
      aria-hidden="true"
      className={'brandmark ' + className}
      width="36"
      height="36"
      viewBox="0 0 40 40"
      fill="none"
    >
      <defs>
        <linearGradient id={id} x2=".9" y2=".95">
          <stop stopColor="#7edfff" />
          <stop offset=".55" stopColor="#6996ff" />
          <stop offset="1" stopColor="#8674fa" />
        </linearGradient>
      </defs>
      <rect width="40" height="40" rx="12" fill={'url(#' + id + ')'} />
      <path d="M7 24c5-1 5-14 13-14s9 9 12 10c-6 1-6-4-11-4S16 27 7 24Z" fill="#fff" />
      <path d="M8 29c7-1 8-10 14-10s8 6 11 5c-3 6-8 1-11 1-4 0-6 7-14 4Z" fill="white" opacity=".76" />
    </svg>
  )
}
function Logo() {
  return (
    <span className="logo">
      <span>
        <Activity size={21} />
      </span>
      StatusDrop
    </span>
  )
}
function Dot({ kind = 'ok' }) {
  return <i className={'dot ' + kind} />
}
function Segments({ value, onChange, items, label }) {
  return (
    <div className="segments" role="group" aria-label={label}>
      {items.map(([k, v]) => (
        <button key={k} aria-pressed={k === value} onClick={() => onChange(k)}>
          {v}
        </button>
      ))}
    </div>
  )
}
function Sheet({ title, children, close, small = false }) {
  const ref = useRef(),
    id = useId()
  useEffect(() => {
    let d = ref.current
    d.showModal()
    return () => {
      d.close()
    }
  }, [])
  return (
    <dialog
      ref={ref}
      aria-labelledby={id}
      className={small ? 'small' : ''}
      onCancel={(e) => {
        e.preventDefault()
        close()
      }}
      onClick={(e) => {
        if (e.target === ref.current) close()
      }}
    >
      <div className="sheet">
        <div className="sheetHead">
          <h2 id={id}>{title}</h2>
          <button aria-label={dict[document.documentElement.lang].close} className="icon" onClick={close}>
            <X />
          </button>
        </div>
        {children}
      </div>
    </dialog>
  )
}
function Pulse({ warn = false, off = false }) {
  const id = useId()
  const signal =
    'M0 91H48l5 -4 5 7 6 -3h44l9 -9 6 17 7 -8h38l6 -12 7 26 10 -14h28l14 -33 13 56 20 -102 15 157 14 -87 7 9h36l10 -15 8 28 10 -13h43l7 -6 5 11 6 -5h38'
  return (
    <div className={'pulse' + (warn ? ' amber' : off ? ' neutral' : '')} aria-hidden="true">
      <svg viewBox="0 0 480 180">
        <defs>
          <linearGradient id={id}>
            <stop stopColor="currentColor" stopOpacity="0" />
            <stop offset=".4" stopColor="currentColor" />
            <stop offset="1" stopColor="currentColor" />
          </linearGradient>
        </defs>
        <g stroke={'url(#' + id + ')'} fill="none" strokeLinecap="round" strokeLinejoin="round">
          <path d={signal} strokeWidth="9" opacity=".26" style={{ filter: 'blur(6px)' }} />
          <path d={signal} strokeWidth="2.7" />
          <path d={signal} strokeWidth="3" className="beam" stroke="var(--shimmer)" opacity=".65" />
        </g>
        <circle cx="465" cy="91" r="13" fill="currentColor" opacity=".13" />
        <circle cx="465" cy="91" r="5" fill="currentColor" />
      </svg>
    </div>
  )
}
function Summary({ items }) {
  const bad = items.filter((m) => state(m) === 'degraded').length
  const held = items.filter((m) => !m.active).length,
    none = items.filter((m) => state(m) === 'noData').length,
    stale = items.filter((m) => state(m) === 'stale').length,
    ok = items.length - bad - held - none - stale
  const slices = items.length
  const total = slices * Math.ceil(72 / slices)
  return (
    <section className="surface summary">
      <h3>{t.current}</h3>
      <div className="gaugeContent">
        <div className="ring">
          <svg aria-hidden="true" viewBox="0 0 154 154">
            {Array.from({ length: total }, (_, i) => {
              let phase = i / (total / slices)
              return (
                <path
                  key={i}
                  d="M77 8 V24"
                  transform={'rotate(' + ((i + 0.5) * 360) / total + ' 77 77)'}
                  stroke={phase < ok ? 'var(--mint)' : phase < ok + bad ? 'var(--amber)' : 'var(--border2)'}
                  strokeWidth={Math.max(1, 238 / total)}
                  strokeLinecap="round"
                />
              )
            })}
          </svg>
          <div>
            <strong>
              {ok}
              <small>/{items.length}</small>
            </strong>
            <span>{t.good}</span>
          </div>
        </div>
        <div className="counts">
          {[
            [t.good, ok, 'ok'],
            [t.degr, bad, 'hot'],
            ...(held ? [[t.paused, held, 'off']] : []),
            ...(stale ? [[t.stale, stale, 'off']] : []),
            ...(none || (!held && !stale) ? [[t.noData, none, 'off']] : []),
          ].map(([k, v, cls]) => (
            <div key={k}>
              <Dot kind={cls} />
              <span>{k}</span>
              <b>{v}</b>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}

const root = document.querySelector('#app'),
  l = document.documentElement.lang,
  t = dict[l]
const entryURL = new URL(location.href)
const entryView = entryURL.searchParams.get('view')
if (location.pathname === '/app' && ['alertas', 'correos', 'editor', 'domain'].includes(entryView)) {
  entryURL.hash = '/' + entryView
  entryURL.searchParams.delete('view')
  history.replaceState(null, '', entryURL)
}
const theme = document.documentElement.dataset.theme
const prefs = '?lang=' + l + '&kc_theme=' + theme
document.querySelectorAll('.kn-languages a,.kn-theme a').forEach((a) =>
  a.addEventListener('click', () => {
    a.hash = location.hash
    if (['#/editor', '#/domain'].includes(location.hash)) {
      const id = new URL(location.href).searchParams.get('space')
      if (id) {
        const u = new URL(a.href)
        u.searchParams.set('space', id)
        a.href = u.href
      }
    }
  }),
)
const signIn = '/auth/login' + prefs + '&next=' + encodeURIComponent(location.pathname)
const urlFor = (b, mode) => publicURL(mode === 'public' ? b.design?.slug || b.id : b.id, mode)
const publicURL = (id, mode) => (mode === 'public' ? '/s/' : '/team/') + id + prefs
const when = (ts, time = true) =>
  !ts
    ? '—'
    : new Date(ts * 1000).toLocaleString(l, {
        month: 'short',
        day: 'numeric',
        timeZone: 'UTC',
        ...(time ? { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' } : {}),
      }) + (time ? ' UTC' : '')
const clock = (ts) => new Date(ts * 1000).toISOString().slice(11, 16)
const ratio = ({ up, down }) =>
  up + down === 0
    ? '—'
    : (up / (up + down)).toLocaleString(l, {
        style: 'percent',
        minimumFractionDigits: 2,
        maximumFractionDigits: 2,
      })
const ms = (v) => (v >= 0 ? v + ' ms' : '—')
const services = (b) =>
  b.monitors.flatMap((m) => m.issues.map((x) => ({ ...x, service: m }))).sort((a, b) => b.opened - a.opened)
function overall(list) {
  const key = coverage(list)
  return { warn: key === 'partial', off: key !== 'ready' && key !== 'partial', label: t[key] }
}
async function api(url, body, signal) {
  const response = await fetch(url, {
    method: body ? 'POST' : 'GET',
    headers: body ? { 'Content-Type': 'application/json', 'X-StatusDrop': '1' } : {},
    credentials: 'same-origin',
    cache: 'no-store',
    body: body ? JSON.stringify(body) : undefined,
    signal,
  })
  if (!response.ok) {
    const error = await response.json().catch(() => ({}))
    throw new Error(error.code || 'failure')
  }
  return response.status === 204 ? null : response.json()
}
function useResource(url, version = 0, period = 30000) {
  const [result, set] = useState({})
  useEffect(() => {
    let request = null,
      active = true
    async function load() {
      if (!active || request) return
      request = new AbortController()
      try {
        const value = await api(url, null, request.signal)
        if (active) set({ value, url })
      } catch (error) {
        if (active) set({ error: error.message, url })
      } finally {
        request = null
      }
    }
    const refresh = () => {
      if (!document.hidden) load()
    }
    load()
    const timer = setInterval(refresh, period)
    document.addEventListener('visibilitychange', refresh)
    window.addEventListener('pageshow', refresh)
    return () => {
      active = false
      request?.abort()
      clearInterval(timer)
      document.removeEventListener('visibilitychange', refresh)
      window.removeEventListener('pageshow', refresh)
    }
  }, [url, version, period])
  // Keep the reader mounted while fetching another period of the same public page.
  if (
    result.value?.design &&
    url.startsWith('/api/boards/public/') &&
    result.url.split('?')[0] === url.split('?')[0]
  )
    return result
  return result.url === url ? result : {}
}
function Avatar({ name }) {
  return <span className="avatar">{name ? name.slice(0, 2).toUpperCase() : <UserRound size={17} />}</span>
}
function ServiceIcon({ m }) {
  const icon = /api/i.test(m.name)
    ? 1
    : /video|vídeo/i.test(m.name)
      ? 4
      : /backup|copias/i.test(m.name)
        ? 5
        : /login|auth|sesión/i.test(m.name)
          ? 2
          : /file|archiv|cdn/i.test(m.name)
            ? 3
            : 0
  const Icon = [Globe2, Braces, KeyRound, CloudUpload, Film, DatabaseBackup][icon]
  return (
    <span className={'serviceIcon tone' + icon}>
      <Icon size={19} />
    </span>
  )
}
function State({ m }) {
  const s = state(m)
  const [color, dot] =
    s === 'healthy' ? ['success', 'ok'] : s === 'degraded' ? ['warning', 'hot'] : ['gray', 'off']
  return (
    <span className={'status ' + color}>
      <Dot kind={dot} />
      {t[s]}
    </span>
  )
}
function History({ b, m, wide = false }) {
  const [tip, pick] = useState(-1)
  return (
    <span className={cx('bars', wide && 'wide')} aria-hidden="true" onPointerLeave={() => pick(-1)}>
      {m.points.map((p, i) => (
        <span
          key={i}
          className={cx('tick', p.down ? 'hot' : p.up ? 'ok' : 'off')}
          onPointerEnter={(e) => {
            if (e.pointerType === 'mouse') pick(i)
          }}
        >
          {tip === i && (
            <span
              className={
                'hint ' + (i < m.points.length / 3 ? 'start' : i > m.points.length * 0.66 ? 'end' : '')
              }
            >
              {b.days === 1 ? clock(b.start + i * b.step) + ' UTC' : when(b.start + i * b.step, false)} ·{' '}
              {p.up + p.down ? ratio(p) : t.noData}
            </span>
          )}
        </span>
      ))}
    </span>
  )
}
function Plot({ b, list }) {
  const [hover, point] = useState(null),
    gid = useId()
  const arr = Array.from({ length: list[0].points.length }, (_, i) => {
    const points = list.map((m) => m.points[i]).filter((p) => p.up && p.ms)
    const n = points.reduce((a, p) => a + p.up, 0)
    return !n ? null : Math.round(points.reduce((a, p) => a + p.ms * p.up, 0) / n)
  })
  const last = arr.findLastIndex((v) => v !== null)
  const max = Math.max(30, Math.ceil(Math.max(...arr) / 30) * 30)
  const x = (i) => (600 * i) / (arr.length - 1),
    y = (v) => 125 - (120 * v) / max
  const active = hover ?? last
  const runs = []
  arr.forEach((v, i) => {
    if (v == null) return
    if (!i || arr[i - 1] == null) runs.push([])
    runs.at(-1).push(i)
  })
  const stamp = (i) => (b.days === 1 ? clock(b.start + i * b.step) : when(b.start + i * b.step, false))
  const totals = list.reduce((a, m) => ({ up: a.up + m.up, down: a.down + m.down }), { up: 0, down: 0 })
  return (
    <section className="surface trend">
      <div className="graphTop">
        <div>
          <span>{t.response}</span>
          <div className="metric">
            {arr[active] ?? '—'} <small>ms</small>
          </div>
        </div>
        <div>
          <span>{t.uptime}</span>
          <div className="metric">{ratio(totals)}</div>
        </div>
      </div>
      <div
        className="chart"
        role="img"
        aria-label={t.response + ' ' + ms(arr[last] ?? -1)}
        onPointerMove={(e) => {
          const r = e.currentTarget.getBoundingClientRect()
          point(
            Math.max(
              0,
              Math.min(arr.length - 1, Math.round(((e.clientX - r.left) / r.width) * (arr.length - 1))),
            ),
          )
        }}
        onPointerLeave={() => point(null)}
      >
        {[0, 1, 2, 3].map((i) => (
          <div className="gridLine" key={i} style={{ top: ((5 + i * 40) / 130) * 100 + '%' }}>
            <span>{Math.round(max - (max * i) / 3)}</span>
          </div>
        ))}
        <svg viewBox="0 0 600 130" preserveAspectRatio="none">
          <defs>
            <linearGradient x1="0" y1="0" x2="0" y2="1" id={gid}>
              <stop stopColor="currentColor" stopOpacity=".4" />
              <stop offset="1" stopColor="currentColor" stopOpacity=".008" />
            </linearGradient>
          </defs>
          {runs.map((run) => {
            const d = run
              .map((i, j) => {
                const px = x(i),
                  py = y(arr[i]),
                  mid = (px + x(i - 1)) / 2
                return j
                  ? ' C' + mid + ' ' + y(arr[i - 1]) + ' ' + mid + ' ' + py + ' ' + px + ' ' + py
                  : 'M' + px + ' ' + py
              })
              .join('')
            return (
              <g key={run[0]}>
                {run.length === 1 ? (
                  <circle cx={x(run[0])} cy={y(arr[run[0]])} r="3" fill="currentColor" />
                ) : (
                  <>
                    <path
                      fill={'url(#' + gid + ')'}
                      d={d + ' L' + x(run.at(-1)) + ' 130H' + x(run[0]) + 'Z'}
                    />
                    <path
                      d={d}
                      stroke="currentColor"
                      strokeWidth="2.15"
                      vectorEffect="non-scaling-stroke"
                      fill="none"
                    />
                  </>
                )}
              </g>
            )
          })}
        </svg>
        {last < 0 && <span className="noData">{t.noData}</span>}
        {arr[active] != null && (
          <i className="live" style={{ left: x(active) / 6 + '%', top: y(arr[active]) / 1.3 + '%' }} />
        )}
        {hover !== null && (
          <div className="guide" style={{ left: x(active) / 6 + '%' }}>
            <b style={{ [active > arr.length * 0.5 ? 'right' : 'left']: 8 }}>
              {stamp(active)} · {ms(arr[active] ?? -1)}
            </b>
          </div>
        )}
        <div className="ticks">
          {[0, 1, 2, 3, 4].map((i) => (
            <span key={i}>{i === 4 ? t.now : stamp(Math.round(((arr.length - 1) * i) / 4))}</span>
          ))}
        </div>
      </div>
    </section>
  )
}
function Timeline({ issue: i, edit }) {
  const m = i.service
  const notes = [
    ...(i.closed ? [{ ts: i.closed, message: t.resolved }] : []),
    ...[...(i.updates || [])].reverse(),
    { ts: i.opened, message: t.investigating },
  ]
  return (
    <article className={'surface issue' + (i.closed ? '' : ' openIssue')}>
      <div className="issueHeader">
        <div>
          <div className={'status ' + (i.closed ? 'success' : 'warning')}>
            {i.closed ? <CircleCheck /> : <TriangleAlert />}
            {i.closed ? t.resolved : t.incident}
          </div>
          <h2>{i.title === m.name + ' is failing' ? t.autoIssue : i.title}</h2>
          <span>
            {when(i.opened)} · {m.name}
          </span>
        </div>
        {edit && !i.closed && (
          <div className="actions">
            <button className="secondary" onClick={() => edit('update', m)}>
              <Plus />
              {t.note}
            </button>
            <button className="secondary" onClick={() => edit('resolve', m)}>
              <Check />
              {t.resolve}
            </button>
          </div>
        )}
      </div>
      <div className="timeline">
        {notes.map((n, j) => (
          <div key={j}>
            <small>
              {clock(n.ts)} UTC
              <br />
              {when(n.ts, false)}
            </small>
            <div>
              <p>{n.message}</p>
            </div>
          </div>
        ))}
      </div>
    </article>
  )
}
function Logout() {
  return (
    <form method="post" action={'/auth/logout' + prefs}>
      <button className="secondary">
        <LogOut />
        {t.logout}
      </button>
    </form>
  )
}
function Gate({ error }) {
  const locked = error === 'login' || (error === 'denied' && location.pathname.startsWith('/team/'))
  return (
    <main className="gate">
      <section className="surface login">
        <Logo />
        <div className="lockArt">
          <span>{locked ? <LockKeyhole /> : <Info />}</span>
        </div>
        <h1>{locked ? t.locked : t.unavailable}</h1>
        <p>
          {error === 'login'
            ? t.lockedText
            : locked
              ? t.denied
              : error === 'denied'
                ? t.unavailable
                : t.failure}
        </p>
        {error === 'login' ? (
          <a href={signIn} className="primary">
            <span className="k" />
            {t.login}
          </a>
        ) : locked ? (
          <>
            <a className="primary" href={'/app' + prefs}>
              {t.loginPanel}
            </a>
            <Logout />
          </>
        ) : (
          <button className="secondary" onClick={() => location.reload()}>
            {t.retry}
          </button>
        )}
      </section>
    </main>
  )
}
function Loading() {
  return (
    <div className="blank" role="status">
      {t.loading}
    </div>
  )
}
function Share({ url, title = t.copy, close }) {
  const [copied, set] = useState(false),
    field = useRef(null)
  async function copy() {
    field.current.select()
    try {
      await navigator.clipboard.writeText(url)
      set(true)
    } catch {
      document.execCommand('copy') && set(true)
    }
  }
  return (
    <Sheet close={close} title={title} small>
      <div className="stack">
        {title === t.feed && <p>{t.feedCopy}</p>}
        <input aria-label={t.copy} readOnly ref={field} value={url} onClick={(e) => e.target.select()} />
        <button className="primary" onClick={copy}>
          {copied ? <Check /> : <Link2 />}
          {copied ? t.copied : t.copy}
        </button>
      </div>
    </Sheet>
  )
}

function Reader() {
  const [stage, token = ''] = useHash()
  const [, route, pathID] = location.pathname.split('/'),
    id = root.dataset.domainSpace || pathID,
    team = route === 'team'
  const [override, range] = useState(0),
    [selected, expand] = useState(''),
    [share, open] = useState('')
  const { value: b, error } = useResource(
    '/api/boards/' + (team ? 'team' : 'public') + '/' + id + (override ? '?days=' + override : ''),
  )
  const days = override || b?.days || 30
  const title = b?.title || (team ? t.personalTitle : t.publicTitle)
  useEffect(() => {
    document.title = b ? b.name + ' · ' + (b.design ? 'StatusDrop' : title) : 'StatusDrop'
  }, [title, b?.name])
  const q = (lang, mode) => '?lang=' + lang + '&kc_theme=' + mode
  const prefsBar = (
    <header className="readerBar">
      <div className="wrap">
        <label className="miniSelect">
          <span>{l.toUpperCase()}</span>
          <ChevronDown size={14} />
          <select
            value={l}
            aria-label={t.language}
            onChange={(e) => (location.search = q(e.target.value, theme))}
          >
            {languages.map((v, i) => (
              <option key={v} value={v}>
                {titles[i]}
              </option>
            ))}
          </select>
        </label>
        <a
          className="icon"
          href={
            q(
              l,
              theme === 'light' ||
                (theme === 'system' && matchMedia('(prefers-color-scheme: light)').matches)
                ? 'dark'
                : 'light',
            ) + location.hash
          }
          aria-label={t.theme}
        >
          {theme === 'light' ? <Moon /> : <Sun />}
        </a>
      </div>
    </header>
  )
  if (
    !team &&
    ['subscribe', 'confirm', 'manage', 'ok', 'cancel', 'cancelled'].includes(stage) &&
    (stage !== 'subscribe' || b?.subscriptions) &&
    (b || (error === 'denied' && stage !== 'subscribe'))
  )
    return (
      <ReaderFlow
        key={stage + token}
        {...{
          stage,
          token,
          t,
          l,
          Mark: b?.design?.logo
            ? () => <img src={b.design.logo} alt="" width="34" height="34" style={{ borderRadius: 9 }} />
            : Mark,
          Logo,
          prefs: prefsBar,
          api,
          space: b?.id || id,
          visible: b?.monitors || [],
          ServiceIcon,
          name: b?.name || 'StatusDrop',
        }}
      />
    )
  if (!b)
    return (
      <>
        {prefsBar}
        {error ? <Gate error={error} /> : <Loading />}
      </>
    )
  if (!team && b.design) return <PublicPage b={b} range={range} lang={l} base={t} />
  const items = b.monitors,
    { warn, off, label } = overall(items),
    issues = services(b),
    recent = issues.filter((i) => i.closed)
  return (
    <>
      {prefsBar}
      <main className="board">
        <div className="mast">
          <div>
            <Mark />
            <strong>{b.name}</strong>
            {team && (
              <span className="tag">
                <LockKeyhole />
                {t.private}
              </span>
            )}
          </div>
          {team ? (
            <Logout />
          ) : (
            <div className="boardSubscribe">
              <button className="icon" aria-label="RSS" title="RSS" onClick={() => open('rss')}>
                <Rss size={18} />
              </button>
              {b.subscriptions && (
                <a className="primary" href="#/subscribe">
                  <Bell />
                  {t.alerts}
                </a>
              )}
            </div>
          )}
        </div>
        <section className={cx('hero', warn ? 'degraded' : off && 'quiet')}>
          <div className="heroText">
            <div className="eyebrow">
              <i />
              {title}
            </div>
            <h1>
              {warn ? <TriangleAlert /> : off ? <Info /> : <CircleCheck />}
              {label}
            </h1>
            <div className="muted">
              <Clock3 />
              {t.updated} · {clock(b.now)} UTC {team && <span>· {t.restricted}</span>}
            </div>
          </div>
          <Pulse warn={warn} off={off} />
        </section>
        {!team &&
          b.windows?.map((w, i) => (
            <MaintenanceNotice key={i} c={{ a: { slots: [w] }, t, l, visible: items }} />
          ))}
        {issues
          .filter((i) => !i.closed)
          .map((i, k) => (
            <Timeline key={k} issue={i} />
          ))}
        {items.length > 0 && (
          <section className="surface publicTable">
            <div className="listHead">
              <h2>
                {t.services}
                <span className="badge">{items.length}</span>
              </h2>
              <Segments
                value={days}
                onChange={range}
                label={t.period}
                items={[7, 30, 90].map((n) => [n, n + ' ' + t.days])}
              />
            </div>
            {items.map((m) => {
              const on = selected === m.id
              return (
                <article className={cx('publicRow', on && 'expanded')} key={m.id}>
                  <button className="expand" aria-expanded={on} onClick={() => expand(on ? '' : m.id)}>
                    <span className="service">
                      <ServiceIcon m={m} />
                      <span>
                        <strong>{m.name}</strong>
                        <State m={m} />
                      </span>
                    </span>
                    <History b={b} m={m} wide />
                    <b>{ratio(m)}</b>
                    <ChevronDown />
                  </button>
                  {on && (
                    <div className="expandDetail">
                      <span>
                        {t.lat} · 24 h<strong>{ms(m.p95)}</strong>
                      </span>
                      <span>
                        {t.last}
                        <strong>{when(m.last)}</strong>
                      </span>
                      <span>
                        {t.uptime} · {days} {t.days}
                        <strong>{ratio(m)}</strong>
                      </span>
                    </div>
                  )}
                </article>
              )
            })}
            <div className="legend">
              <span>
                <Dot />
                {t.healthy}
              </span>
              <span>
                <Dot kind="hot" />
                {t.incident}
              </span>
              <span>
                <Dot kind="off" />
                {t.noData}
              </span>
              <span>
                {when(b.start, false)} — {t.today}
              </span>
            </div>
          </section>
        )}
        {!!recent.length && (
          <section className="stack recent">
            <h2>{t.recent}</h2>
            {recent.slice(0, 10).map((i, k) => (
              <Timeline key={k} issue={i} />
            ))}
          </section>
        )}
        <footer>
          <span>
            {t.powered}{' '}
            <a href={'/app' + prefs}>
              <Logo />
            </a>
          </span>
          <button className="inline" onClick={() => open('copy')}>
            <Link2 />
            {t.copy}
          </button>
        </footer>
        {share && (
          <Share
            title={share === 'rss' ? t.feed : t.copy}
            url={
              location.origin +
              (root.dataset.domainSpace ? '' : location.pathname) +
              (share === 'rss' ? '/feed.xml' : prefs)
            }
            close={() => open('')}
          />
        )}
      </main>
    </>
  )
}
function Details({ b, m, edit, close }) {
  const pages = previews.filter(([k]) => b.settings[k].includes(m.id))
  return (
    <Sheet title={t.help} close={close}>
      <div className="detailTop">
        <ServiceIcon m={m} />
        <div>
          <h2>{m.name}</h2>
          <small>{m.target}</small>
        </div>
        <State m={m} />
      </div>
      <Plot list={[m]} b={b} />
      <div className="monitorPages">
        <span>{t.shown}</span>
        <div>
          {!pages.length && (
            <>
              <b>{t.onlyMe}</b>
              <a className="toPages" href="#/paginas" onClick={close}>
                {t.pages}
                <ArrowRight />
              </a>
            </>
          )}
          {pages.map(([k, key, I]) => (
            <a key={k} href={urlFor(b, k)} target="_blank" rel="noopener">
              <I />
              {t[key]}
              <ArrowUpRight />
            </a>
          ))}
        </div>
      </div>
      <div className="checks">
        <h3>{t.checks}</h3>
        {(m.checks || []).map((c, i) => (
          <div key={i}>
            <Clock3 />
            <span>{when(c.at)}</span>
            <span className={c.ok ? 'success' : 'warning'}>
              {c.ok ? <CircleCheck /> : <TriangleAlert />}
              {c.code || '—'}
            </span>
            <b>{ms(c.ms)}</b>
          </div>
        ))}
        {!m.last && <p>{t.noChecks}</p>}
        {m.stale && <p>{t.staleHint}</p>}
      </div>
      <div className="bottomBar">
        <button className="secondary" onClick={() => edit(m.active ? 'pause' : 'resume', m)}>
          {m.active ? <Pause /> : <Play />}
          {m.active ? t.pause : t.resume}
        </button>
        <button className="primary" onClick={() => edit('monitor', m)}>
          <Pencil />
          {t.editMon}
        </button>
      </div>
    </Sheet>
  )
}
function Editor({ b, info, dialog, edit, close, commit }) {
  const { kind: k, item: m, revision } = dialog
  const [error, fail] = useState(''),
    [busy, setBusy] = useState(false)
  const page = k === 'page',
    mon = k === 'monitor',
    issue = ['incident', 'update'].includes(k)
  const [ids, setIDs] = useState(page ? b.settings[m] : []),
    [ack, confirm] = useState(false)
  const mustConfirm = page && m === 'public' && ids.some((id) => !b.settings.public.includes(id))
  if (k === 'detail')
    return <Details b={b} m={b.monitors.find((item) => item.id === m.id) || m} edit={edit} close={close} />
  if (k === 'share') return <Share url={location.origin + urlFor(b, m)} close={close} />
  const title = {
    monitor: m ? t.editMon : t.add,
    page: t.editPage,
    invite: t.inviteTitle,
    remove: m?.pending ? t.revoke : t.accessGone,
    resolve: t.resolve,
    update: t.note,
    incident: t.newIssue,
    space: t.newSpace,
    rename: t.rename,
    pause: t.pause,
    resume: t.resume,
    accept: t.join,
  }[k]
  const { limits } = info
  let usage
  if (mon && !m) usage = [t.monitors, b.monitors.length, limits?.monitors, t.fullMonitors]
  if (k === 'space')
    usage = [
      t.teamSpaces,
      info.spaces.filter((s) => s.role === 'owner' && !s.personal).length,
      limits?.teamSpaces,
      t.fullSpaces,
    ]
  if (k === 'invite') usage = [t.readerSlots, b.settings.members.length, limits?.readers, t.fullReaders]
  const capacity = usage?.[2] ? (
    <div className="capacity">
      <span>{usage[0]}</span>
      <b>
        {usage[1]} / {usage[2]}
      </b>
    </div>
  ) : null
  if (capacity && usage[1] >= usage[2]) {
    return (
      <Sheet close={close} title={title} small>
        {capacity}
        <p>{usage[3]}</p>
        <div className="bottomBar">
          <button className="primary" onClick={close}>
            {t.close}
          </button>
        </div>
      </Sheet>
    )
  }
  async function submit(e) {
    e.preventDefault()
    if (busy || (mustConfirm && !ack)) return
    const data = new FormData(e.currentTarget),
      payload = { revision }
    if (m?.id) payload.id = m.id
    for (const field of ['target', 'name', 'email', 'id'])
      if (data.has(field)) payload[field] = data.get(field).trim()
    function invalid(field, message) {
      fail(message)
      e.currentTarget.elements.namedItem(field).focus()
    }
    if (mon) {
      if (!payload.name) return invalid('name', t.invalidData)
      if (
        b.monitors.some((x) => x.id !== payload.id && x.name.toLowerCase() === payload.name.toLowerCase())
      )
        return invalid('name', t.duplicateMonitor)
      if (payload.target !== m?.target) payload.target = monitorTarget(payload.target)
      if (!payload.target) return invalid('target', t.badTarget)
      payload.interval = Number(data.get('interval'))
    }
    if (k === 'invite') {
      const email = payload.email.toLowerCase()
      if (
        info.email?.toLowerCase() === email ||
        b.settings.members.some((v) => v.email.toLowerCase() === email)
      )
        return invalid('email', t.alreadyInvited)
    }
    if (page) Object.assign(payload, { audience: m, selected: ids, confirm: ack })
    setBusy(true)
    try {
      await commit(k, payload)
    } catch (err) {
      if (err.message === 'limit' && k === 'invite' && limits?.dailyInvites)
        fail(t.inviteLimit.replace('{n}', limits.dailyInvites))
      else fail(err.message === 'invalid' && !mon ? t.invalidData : t[err.message] || t.failure)
      setBusy(false)
    }
  }
  return (
    <Sheet close={close} title={title} small={!page}>
      <form onSubmit={submit} onChange={() => error && fail('')}>
        {capacity}
        {mon ? (
          <>
            <label>
              {t.name}
              <input
                required
                autoFocus
                name="name"
                maxLength={64}
                defaultValue={m?.name}
                placeholder="Portfolio"
              />
            </label>
            <label>
              {t.target}
              <input
                type="text"
                inputMode="url"
                autoCapitalize="none"
                spellCheck={false}
                name="target"
                required
                maxLength={2048}
                defaultValue={m?.target}
                placeholder="example.org/health"
              />
            </label>
            <small>{t.domainHint}</small>
            <label>
              {t.interval}
              <select name="interval" defaultValue={m?.interval || 60}>
                {intervals(m?.interval).map((sec) => (
                  <option key={sec} value={sec}>
                    {sec % 60 === 0 ? sec / 60 + ' min' : sec + ' s'}
                  </option>
                ))}
              </select>
            </label>
            {!m && (
              <p className="privateNote">
                <LockKeyhole />
                {t.privateDefault}
              </p>
            )}
          </>
        ) : page ? (
          <>
            <div className="pageAudience">
              {m === 'public' ? <Globe /> : <LockKeyhole />}
              <div>
                <b>{m === 'public' ? t.publicPage : t.privatePage}</b>
                <span>{m === 'public' ? t.everyone : t.restricted}</span>
              </div>
            </div>
            <label>
              {t.pageTitle}
              <input name="name" required maxLength={64} defaultValue={pageTitle(b, m)} />
            </label>
            <fieldset>
              <legend>
                {t.choose} · {ids.length}
              </legend>
              {!b.monitors.length && <p>{t.empty}</p>}
              {b.monitors.map((x) => (
                <label className="checkRow" key={x.id}>
                  <input
                    type="checkbox"
                    checked={ids.includes(x.id)}
                    onChange={(e) => {
                      confirm(false)
                      setIDs(e.target.checked ? [...ids, x.id] : ids.filter((v) => v !== x.id))
                    }}
                  />
                  <ServiceIcon m={x} />
                  <span>{x.name}</span>
                  {state(x) === 'degraded' && <TriangleAlert className="warning" />}
                </label>
              ))}
            </fieldset>
            {mustConfirm ? (
              <label className="checkRow ack">
                <input type="checkbox" required checked={ack} onChange={(e) => confirm(e.target.checked)} />
                {t.publishAck}
              </label>
            ) : (
              <small>{t.hiddenUrls}</small>
            )}
          </>
        ) : k === 'invite' ? (
          <>
            <p>{t.inviteHint}</p>
            <label>
              {t.email}
              <input type="email" name="email" required autoFocus maxLength={254} />
            </label>
          </>
        ) : issue ? (
          <>
            {k === 'incident' && (
              <label>
                {t.service}
                <select name="id" required>
                  {b.monitors
                    .filter((x) => !x.issues.some((i) => !i.closed))
                    .map((x) => (
                      <option key={x.id} value={x.id}>
                        {x.name}
                      </option>
                    ))}
                </select>
              </label>
            )}
            <label>
              {t.message}
              <input name="name" required maxLength={200} />
            </label>
            <small>{t.visibleNote}</small>
          </>
        ) : k === 'space' || k === 'rename' ? (
          <label>
            {t.spaceName}
            <input
              required
              name="name"
              autoFocus
              maxLength={48}
              defaultValue={k === 'rename' ? b.name : ''}
            />
          </label>
        ) : (
          <p>{m?.email || m?.name}</p>
        )}
        {error && <p role="alert">{error}</p>}
        <div className="bottomBar">
          <button type="button" className="secondary" onClick={close}>
            {t.cancel}
          </button>
          <button className="primary" type="submit" disabled={busy || (mustConfirm && !ack)}>
            {busy
              ? t.loading
              : mon && !m
                ? t.new
                : page || mon || k === 'rename'
                  ? t.save
                  : k === 'invite'
                    ? t.invite
                    : title}
          </button>
        </div>
      </form>
    </Sheet>
  )
}
const pageTitle = (b, k) => b.settings[k + 'Title'] || (k === 'public' ? t.publicTitle : t.personalTitle)
function Pages({ b, edit }) {
  return (
    <div className="pagePairs">
      {previews.map(([k, key, I], index) => {
        const design = index ? null : b.design
        const items = design?.groups.flatMap((g) => g.items || []) || []
        const list = b.monitors.filter((m) => b.settings[k].includes(m.id))
        if (design) {
          const order = new Map(items.map((v, i) => [v.id, i]))
          list.sort((a, b) => (order.get(a.id) ?? -1) - (order.get(b.id) ?? -1))
        }
        const { warn, off, label } = overall(list),
          path = urlFor(b, k)
        return (
          <section key={k} className="surface pageCard">
            <button
              onClick={() =>
                index || list.length ? window.open(path, '_blank', 'noopener') : (location.hash = '/editor')
              }
              className="miniPage"
              aria-label={t.view + ' · ' + t[key]}
            >
              <div className="miniWindow">
                <span>
                  {design?.logo ? (
                    <img alt="" width="20" height="20" style={{ borderRadius: 6 }} src={design.logo} />
                  ) : (
                    <Mark />
                  )}
                  {design ? pageTitle(b, k) : b.name}
                </span>
                <div
                  style={
                    design?.banner
                      ? {
                          backgroundImage:
                            'linear-gradient(90deg,#09122bed,transparent),' + artwork(design.cover),
                          backgroundSize: 'cover',
                          backgroundPosition: 'center 48%',
                          margin: '9px 0',
                          borderRadius: 8,
                        }
                      : undefined
                  }
                >
                  <b style={design?.banner ? { color: 'white', padding: '13px' } : undefined}>{label}</b>
                  {!design?.banner && <Pulse warn={warn} off={off} />}
                </div>
                {list.slice(0, 3).map((m) => (
                  <div className="miniRow" key={m.id}>
                    <span>{items.find((i) => i.id === m.id)?.name || m.name}</span>
                    <History m={m} b={b} />
                  </div>
                ))}
              </div>
            </button>
            <div className="pageBody">
              <div className="inline">
                <I />
                {t[key]}
                <span className="badge">{list.length}</span>
              </div>
              <h2>{pageTitle(b, k)}</h2>
              <p>{index ? t.restricted : t.everyone}</p>
              <div className="rowActions">
                {!index && (
                  <a className="primary" href="#/editor">
                    <Pencil />
                    {translator(l)('customize')}
                  </a>
                )}
                {!index && (b.settings.domainHost || b.settings.domainContact) && (
                  <a className="secondary" href="#/domain">
                    <Globe />
                    {domainText(l)(b.settings.domainContact ? 'offerLink' : 'domain')}
                  </a>
                )}
                {!!index && (
                  <button className="primary" onClick={() => edit('page', k)}>
                    <Pencil />
                    {t.edit}
                  </button>
                )}
                {(index || list.length > 0) && (
                  <>
                    <a className="secondary" href={path} target="_blank" rel="noopener">
                      {t.view}
                      <ArrowUpRight />
                    </a>
                    <button
                      className="icon"
                      title={t.copy}
                      aria-label={t.copy}
                      onClick={() => edit('share', k)}
                    >
                      <Link2 />
                    </button>
                  </>
                )}
              </div>
            </div>
          </section>
        )
      })}
    </div>
  )
}

function Monitors({ b, edit }) {
  const [search, query] = useState(''),
    [choose, select] = useState(''),
    [focused, focus] = useState(false)
  const items = b.monitors.filter(
    (m) =>
      (!choose || choose === state(m)) &&
      [m.name, m.target].join(' ').toLowerCase().includes(search.trim().toLowerCase()),
  )
  return (
    <section className="surface table">
      <div className="listHead">
        <h2>
          {t.monitors} <small className="badge">{items.length}</small>
        </h2>
        <div className="filters">
          <div className={'filterText' + (focused ? ' active' : '')}>
            <button
              className="icon"
              aria-label={focused ? t.clear : t.search}
              onClick={() => {
                query('')
                focus(!focused)
              }}
            >
              {focused ? <X /> : <Search />}
            </button>
            {focused && (
              <input
                autoFocus
                placeholder={t.search}
                aria-label={t.search}
                value={search}
                onChange={(e) => query(e.target.value)}
              />
            )}
          </div>
          <label className="miniSelect">
            <span>{choose ? t[choose] : t.all}</span>
            <ChevronDown size={14} />
            <select aria-label={t.status} value={choose} onChange={(e) => select(e.target.value)}>
              {['', 'healthy', 'degraded', 'paused', 'noData', 'stale'].map((k) => (
                <option key={k} value={k}>
                  {t[k || 'all']}
                </option>
              ))}
            </select>
          </label>
        </div>
      </div>
      <div className="gridRow gridHeader">
        <span>{t.monitor}</span>
        <span>{t.status}</span>
        <span>
          {t.history} · {b.days === 1 ? '24 h' : b.days + ' ' + t.unit}
        </span>
        <span>{t.uptime}</span>
        <span title={t.last24}>{t.lat}</span>
        <span />
      </div>
      {items.map((m) => (
        <button key={m.id} className="gridRow serviceRow" onClick={() => edit('detail', m)}>
          <span className="service">
            <ServiceIcon m={m} />
            <span>
              <strong>{m.name}</strong>
              <small>{m.target.slice(8)}</small>
            </span>
          </span>
          <State m={m} />
          <History b={b} m={m} />
          <span className="rate">{ratio(m)}</span>
          <span className={cx('ms', state(m) === 'degraded' && 'warning')}>
            {m.active ? ms(m.p95) : '—'}
          </span>
          <ChevronRight className="rowEnd" size={17} />
        </button>
      ))}
      {!items.length && (
        <button
          className="blank"
          onClick={() => {
            select('')
            query('')
          }}
        >
          {t.noResults} · {t.clear}
        </button>
      )}
    </section>
  )
}
function Team({ b, me, edit }) {
  return (
    <section className="surface roster">
      <div>
        <h2>{b.name}</h2>
        <p>{t.teamDesc}</p>
      </div>
      <div className="person">
        <Avatar name={me} />
        <strong>{me}</strong>
        <small>{t.owner}</small>
      </div>
      {b.settings.members.map((v, i) => (
        <div key={v.id} className="person">
          <Avatar name={v.email} />
          <strong>{v.email}</strong>
          <small>{v.pending ? t.pending : t.member}</small>
          <button
            className="icon"
            aria-label={v.pending ? t.revoke : t.accessGone}
            onClick={() => edit('remove', v)}
          >
            <X />
          </button>
        </div>
      ))}
    </section>
  )
}
function Popup({ children, icon, label, kind, cls = 'icon' }) {
  const [on, set] = useState(false),
    ref = useRef(null)
  useEffect(() => {
    const away = (e) => {
      if (e.key === 'Escape' || !ref.current?.contains(e.target)) set(false)
    }
    if (on) {
      document.addEventListener('pointerdown', away)
      document.addEventListener('keydown', away)
    }
    return () => {
      document.removeEventListener('pointerdown', away)
      document.removeEventListener('keydown', away)
    }
  }, [on])
  return (
    <div className={'pop ' + kind} ref={ref}>
      <button className={cls} onClick={() => set(!on)} aria-label={label} aria-expanded={on}>
        {icon}
      </button>
      {on && (
        <div
          className="popover"
          onClick={(event) => {
            // Let native navigation and the logout form complete before unmount.
            if (event.target.closest('button') && !event.target.closest('form')) set(false)
          }}
        >
          {children}
        </div>
      )}
    </div>
  )
}
const routeKey = () =>
  [...nav, ['domain', 'pages', Globe], ['editor', 'pages', PanelTop], ['correos', 'inbox', Inbox]].find(
    ([key]) => key === location.hash.split('/')[1],
  ) || nav[0]
function Dashboard({ info, selected, auth, refresh, changeSpace, version }) {
  const [view, page] = useState(routeKey)
  const [, ...parts] = useHash()
  const [problem, fail] = useState('')
  const saving = useRef(false)
  const [scope, period] = useState(1),
    [mobile, toggle] = useState(false),
    [dialog, show] = useState(null),
    [note, flash] = useState('')
  const [route, key] = view
  const rootPath = '/api/spaces/' + selected.id
  const { value: b, error } = useResource(
    rootPath + '?days=' + (route === 'editor' ? 90 : scope),
    version,
    route === 'alertas' ? 4500 : 30000,
  )
  const timer = useRef(null),
    drawer = useRef(null),
    trigger = useRef(null)
  useEffect(() => {
    const changed = () => {
      page(routeKey())
      fail('')
      toggle(false)
      show(null)
      scrollTo(0, 0)
    }
    const exit = (e) => {
      if (e.key === 'Escape' && !document.querySelector('dialog[open]')) toggle(false)
    }
    window.addEventListener('hashchange', changed)
    document.addEventListener('keydown', exit)
    return () => {
      window.removeEventListener('hashchange', changed)
      document.removeEventListener('keydown', exit)
      clearTimeout(timer.current)
    }
  }, [])
  useEffect(() => {
    document.title = t[key] + ' · ' + selected.name + ' · StatusDrop'
  }, [key, selected.name])
  useEffect(() => {
    if (!mobile) return
    drawer.current?.focus()
    const q = matchMedia('(min-width:1061px)'),
      hide = () => {
        if (q.matches) toggle(false)
      }
    q.addEventListener('change', hide)
    return () => {
      q.removeEventListener('change', hide)
      trigger.current?.focus()
    }
  }, [mobile])
  if (!b) return error ? <Gate error={error} /> : <Loading />
  const me = info.email || auth.username
  const cfg = b.settings,
    items = b.monitors,
    issues = services(b),
    opened = issues.filter((i) => !i.closed),
    pending = info.spaces.filter((s) => s.role === 'pending')
  const edit = (kind, item) => {
    toggle(false)
    show({ kind, item, revision: cfg.revision })
  }
  const close = () => show(null)
  const go = (id) => {
    close()
    toggle(false)
    changeSpace(id)
    location.hash = '/resumen'
  }
  async function commit(action, payload) {
    if (action === 'space') {
      const result = await api('/api/spaces', { name: payload.name })
      refresh()
      go(result.created)
      return
    }
    if (action === 'accept') {
      await api('/api/spaces/' + payload.id + '/accept', {})
      location.assign(publicURL(payload.id, 'team'))
      return
    }
    await api(rootPath + '/' + action, { ...payload, lang: l })
    close()
    refresh()
    flash(t.saved)
    clearTimeout(timer.current)
    timer.current = setTimeout(() => flash(''), 2200)
  }
  const goAlert = (page, sub = '') => {
    if (page === 'publica') {
      if (cfg.public.length) {
        location.assign(urlFor(b, 'public'))
        return
      }
      page = 'paginas'
    }
    location.hash = '/' + page + (sub ? '/' + sub : '')
  }
  const put = async (action, payload) => {
    if (saving.current) return false
    saving.current = true
    fail('')
    try {
      await commit(action, { ...payload, revision: cfg.revision })
      return true
    } catch (e) {
      fail(e.message === 'invalid' ? t.invalidData : t[e.message] || t.failure)
      return false
    } finally {
      saving.current = false
    }
  }
  const menu = (
    <button className="icon burger" aria-label={t.menu} ref={trigger} onClick={() => toggle(true)}>
      <Menu />
    </button>
  )
  const alertProps = {
    menu,
    l,
    t,
    ServiceIcon,
    Sheet,
    put,
    go: goAlert,
    slug: (key) => '#/' + key,
    subroute: parts.join('/'),
    email: info.email,
    mail: b.subscriptions,
    name: b.name,
    path: rootPath,
    useResource,
    items: items.map((m) => ({ ...m, paused: !m.active, host: m.target })),
    visible: items.filter((m) => cfg.public.includes(m.id)),
    a: { ...cfg.alerts, logs: cfg.alerts.logs.map((entry) => ({ ...entry, time: clock(entry.created) })) },
    problem,
    clear: () => fail(''),
  }
  const profile = (
    <Popup
      label={t.user}
      kind="profile"
      icon={
        <>
          <Avatar name={me} />
          <ChevronDown size={14} />
        </>
      }
      cls="accountBtn"
    >
      <div className="popNote">
        <strong>{auth.username}</strong>
        <small>{info.email}</small>
      </div>
      {root.dataset.account && (
        <a href={root.dataset.account}>
          <UserRound />
          KaiCorp Account
        </a>
      )}
      {auth.is_admin && (
        <a href={'/admin' + prefs}>
          <ShieldCheck />
          {t.admin}
        </a>
      )}
      <Logout />
    </Popup>
  )
  const sidebar = (
    <aside className={cx('side', mobile && 'opened')}>
      <button className="icon sideClose" ref={drawer} onClick={() => toggle(false)} aria-label={t.close}>
        <X />
      </button>
      <Popup
        label={t.space}
        kind="space"
        cls="spaceBtn"
        icon={
          <>
            {selected.personal ? <Avatar name={me} /> : <Mark />}
            <span>
              <b>{b.name}</b>
              <small>{selected.personal ? t.personal : t.team}</small>
            </span>
            <ChevronsUpDown size={16} />
          </>
        }
      >
        {info.spaces.map((s) =>
          s.role === 'owner' ? (
            <button key={s.id} onClick={() => go(s.id)}>
              {s.personal ? <Avatar name={me} /> : <Mark />}
              <span>{s.name}</span>
              {b.id === s.id && <Check />}
            </button>
          ) : s.role === 'member' ? (
            <a key={s.id} href={publicURL(s.id, 'team')}>
              <LockKeyhole />
              {s.name}
            </a>
          ) : null,
        )}
        <button onClick={() => edit('rename')}>
          <Pencil />
          {t.rename}
        </button>
        <button onClick={() => edit('space')}>
          <PlusCircle />
          {t.newSpace}
        </button>
      </Popup>
      <nav>
        {nav.map(([r, key, I]) => (
          <a
            key={r}
            href={'#/' + r}
            className={cx('nav', route === r && 'selected')}
            aria-current={route === r ? 'page' : undefined}
            onClick={() => toggle(false)}
          >
            <I />
            {t[key]}
            {r === 'incidencias' && opened.length > 0 && <b className="badge amber">{opened.length}</b>}
          </a>
        ))}
      </nav>
      <div className="previews">
        <div className="caption">{t.preview}</div>
        <a
          href="#/correos"
          className={cx('nav', route === 'correos' && 'selected')}
          aria-current={route === 'correos' ? 'page' : undefined}
        >
          <Inbox />
          {t.inbox}
        </a>
        {cfg.public.length > 0 && b.subscriptions && b.design?.updates !== false && (
          <a className="nav" href={urlFor(b, 'public') + '#/subscribe'} target="_blank" rel="noopener">
            <MailCheck />
            {t.subscriber}
            <ArrowUpRight className="endIcon" />
          </a>
        )}
        {previews.map(([r, key, I]) => (
          <a
            key={r}
            className="nav"
            href={r === 'public' && !cfg.public.length ? '#/paginas' : urlFor(b, r)}
            target={r === 'public' && !cfg.public.length ? undefined : '_blank'}
            rel="noopener"
          >
            <I />
            {t[key]}
            <ArrowUpRight className="endIcon" />
          </a>
        ))}
      </div>
      <div className="sideEnd">
        <a className="nav" href={'/' + prefs}>
          <Activity />
          {t.systemStatus}
          <ArrowUpRight className="endIcon" />
        </a>
      </div>
    </aside>
  )
  const add = (
    <button className="primary" onClick={() => edit('monitor')}>
      <Plus />
      {t.add}
    </button>
  )
  if (route === 'domain' && (b.settings.domainHost || b.settings.domainContact))
    return (
      <>
        {createPortal(profile, document.getElementById('profile'))}
        <Domains
          key={b.id}
          b={b}
          api={api}
          base={t}
          lang={l}
          spaces={info.spaces.filter((s) => s.role === 'owner')}
          changeSpace={changeSpace}
          overall={overall}
        />
      </>
    )
  if (route === 'editor')
    return (
      <>
        {createPortal(profile, document.getElementById('profile'))}
        <PageEditor
          b={b}
          base={t}
          lang={l}
          api={api}
          spaces={info.spaces.filter((s) => s.role === 'owner')}
          changeSpace={changeSpace}
          refresh={refresh}
          theme={theme}
        />
      </>
    )
  const listMode = route === 'resumen' || route === 'monitores'
  return (
    <>
      {createPortal(profile, document.getElementById('profile'))}
      {mobile && <button aria-label={t.close} className="dim" onClick={() => toggle(false)} />}
      <div className="shell wrap">
        {sidebar}
        <main className="workspace" inert={mobile}>
          {route === 'alertas' ? (
            <AlertCenter {...alertProps} />
          ) : route === 'correos' ? (
            <EmailGallery {...alertProps} />
          ) : (
            <div className="title">
              <div className="titleGroup">
                <button
                  className="icon burger"
                  aria-label={t.menu}
                  ref={trigger}
                  onClick={() => toggle(true)}
                >
                  <Menu />
                </button>
                <div>
                  <div className="eyebrow">
                    <i />
                    {b.name}
                  </div>
                  <h1>{t[key]}</h1>
                </div>
              </div>
              <div className="actions">
                {listMode && items.length > 0 && (
                  <>
                    <Segments
                      value={scope}
                      onChange={period}
                      items={[
                        [1, '24 h'],
                        [7, '7 ' + t.unit],
                        [30, '30 ' + t.unit],
                      ]}
                      label={t.period}
                    />
                    {add}
                  </>
                )}
                {route === 'equipo' && (
                  <button className="primary" onClick={() => edit('invite')}>
                    <Plus />
                    {t.invite}
                  </button>
                )}
                {route === 'incidencias' && items.length > opened.length && (
                  <button className="primary" onClick={() => edit('incident')}>
                    <Plus />
                    {t.newIssue}
                  </button>
                )}
              </div>
            </div>
          )}
          {pending.map((s) => (
            <button className="notice" key={s.id} onClick={() => edit('accept', s)}>
              <Users />
              <strong>{s.name}</strong>
              <b>
                {t.join}
                <ChevronRight />
              </b>
            </button>
          ))}
          {route === 'resumen' && items.length > 0 && (
            <>
              <div className="overview">
                <Plot b={b} list={items} />
                <Summary items={items} />
              </div>
              {!!opened.length && (
                <a className="notice" href="#/incidencias">
                  <TriangleAlert />
                  <strong>
                    {opened[0].service.name} · {t.incident}
                  </strong>
                  <span>{clock(opened[0].opened)} UTC</span>
                  <b>
                    {t.issueLink}
                    <ChevronRight />
                  </b>
                </a>
              )}
            </>
          )}
          {listMode &&
            (items.length ? (
              <Monitors b={b} edit={edit} />
            ) : (
              <section className="surface empty">
                <div className="bigIcon">
                  <Radio />
                </div>
                <h2>{t.empty}</h2>
                <p>{t.emptyCopy}</p>
                {add}
              </section>
            ))}
          {route === 'incidencias' &&
            (issues.length ? (
              <div className="stack">
                {[...opened, ...issues.filter((i) => i.closed)].map((i, k) => (
                  <Timeline issue={i} edit={edit} key={k} />
                ))}
              </div>
            ) : (
              <div className="surface empty">
                <CircleCheck />
                {t.noIssues}
              </div>
            ))}
          {route === 'paginas' && <Pages b={b} edit={edit} />}
          {route === 'equipo' && <Team b={b} me={me} edit={edit} />}
          <div className="panelFoot">
            <span>
              {b.name} · {when(b.now, false)}
            </span>
            <span>
              {t.updated} {clock(b.now)} UTC
            </span>
          </div>
        </main>
      </div>
      {dialog && (
        <Editor
          key={dialog.kind}
          info={info}
          dialog={dialog}
          b={b}
          edit={edit}
          close={close}
          commit={commit}
        />
      )}
      {note && (
        <div className="toast" role="status">
          <Check />
          {note}
        </div>
      )}
    </>
  )
}
function App() {
  const [version, set] = useState(0),
    [id, select] = useState(() => new URLSearchParams(location.search).get('space') || ''),
    [auth, user] = useState(null),
    [failure, fail] = useState('')
  const { value: info, error } = useResource('/api/spaces', version)
  const refresh = () => set((v) => v + 1)
  useEffect(() => {
    api('/auth/me')
      .then(user)
      .catch((e) => fail(e.message))
  }, [])
  useEffect(() => {
    if (info && !info.spaces.some((s) => s.personal && s.role === 'owner')) {
      api('/api/spaces', { personal: true })
        .then(refresh)
        .catch((e) => fail(e.message))
    }
  }, [info])
  const saved = () => {
    try {
      return sessionStorage.getItem('sd:' + auth.user_id)
    } catch {
      return ''
    }
  }
  const changeSpace = (value) => {
    select(value)
    const url = new URL(location.href)
    url.searchParams.set('space', value)
    history.replaceState(null, '', url)
    try {
      sessionStorage.setItem('sd:' + auth.user_id, value)
    } catch {}
  }
  if (error || failure) return <Gate error={error || failure} />
  if (!info || !auth) return <Loading />
  const owned = info.spaces.filter((s) => s.role === 'owner'),
    selected = owned.find((s) => s.id === (id || saved())) || owned[0]
  if (!selected) return <Loading />
  return (
    <Dashboard
      info={info}
      auth={auth}
      selected={selected}
      key={selected.id}
      changeSpace={changeSpace}
      refresh={refresh}
      version={version}
    />
  )
}
createRoot(root).render(location.pathname === '/app' ? <App /> : <Reader />)
