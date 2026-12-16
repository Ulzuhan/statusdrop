import { useState, useId, useEffect } from 'react'
import { languages } from './copy.mjs'
import {
  Activity,
  ArrowUpRight,
  ArrowLeft,
  ArrowRight,
  CalendarClock,
  CalendarDays,
  ChevronRight,
  ChevronDown,
  CircleCheck,
  CircleX,
  Clock3,
  FlaskConical,
  Globe,
  Globe2,
  Inbox,
  Mail,
  MailCheck,
  Monitor,
  Smartphone,
  Plus,
  Trash2,
  Pencil,
  Play,
  Radio,
  Send,
  SlidersHorizontal,
  TriangleAlert,
  Webhook,
  Bell,
  BellOff,
  ShieldCheck,
  MessagesSquare,
  Settings2,
  CheckCheck,
  UserPlus,
} from 'lucide-react'

const types = {
  down: [CircleX, 'outage', 'red'],
  up: [CircleCheck, 'restored', 'mint'],
  slow: [Activity, 'slow', 'amber'],
  maint: [CalendarDays, 'maintenance', 'blue'],
  confirm: [MailCheck, 'confirmMail', 'mint'],
  invite: [UserPlus, 'inviteMail', 'violet'],
  test: [FlaskConical, 'testMail', 'blue'],
  back: [CircleCheck, 'restored', 'mint'],
  internal: [TriangleAlert, 'outage', 'red'],
}
const destinations = {
  email: [Mail, 'blue'],
  telegram: [Send, 'sky'],
  discord: [MessagesSquare, 'violet'],
  webhook: [Webhook, 'amber'],
}
const langs = ['Español', 'English', 'Français', 'Deutsch']
const chName = (k, t) => (k === 'email' ? t.mail : k.charAt(0).toUpperCase() + k.slice(1))
const newId = () => crypto.randomUUID()
const toggle = (arr, id) => (arr.includes(id) ? arr.filter((x) => x !== id) : [...arr, id])
const enabled = (a, r) => r.channels.filter((k) => a.config[k].on)
const shown = (items, ids) => items.filter((m) => ids.includes(m.id))
const serviceText = (c, ids) =>
  shown(c.items, ids)
    .map((m) => m.name)
    .join(' · ')
const options = (z, s, x) =>
  z.map((k) => (
    <option value={k} key={k}>
      {s ? s(k) : k}
      {x}
    </option>
  ))
const currentDate = () => new Date().toISOString().slice(0, 16)
const day = (date, l) =>
  new Intl.DateTimeFormat(l, {
    timeZone: 'UTC',
    month: 'short',
    day: 'numeric',
    hourCycle: 'h23',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(date + 'Z')) + ' UTC'
const nextSlot = () => new Date(Date.now() + 86400000).toISOString().slice(0, 10) + 'T04:00'
const kindName = (r, t) => (r.type === 'slow' ? t.slow + ' > ' + r.ms + ' ms' : t.outage)
const ruleDefaults = () => ({
  type: 'down',
  ids: [],
  on: true,
  count: 3,
  back: 2,
  ms: 500,
  repeat: 0,
  recover: true,
  channels: ['email'],
})
function Icon({ type, Icon: Glyph, tone, small = false }) {
  const [I, _, color] = types[type] || [Glyph, null, tone]
  return (
    <span className={'ico62 ' + (tone || color) + (small ? ' mini62' : '')}>
      <I />
    </span>
  )
}
function Heading({ c, title, children }) {
  return (
    <div className="title top62">
      <div className="titleGroup">
        {c.menu}
        <div>
          <div className="eyebrow">
            <i />
            {c.name}
          </div>
          <h1>{title}</h1>
        </div>
      </div>
      <div className="actions">{children}</div>
    </div>
  )
}
function Link({ children, onClick, ...props }) {
  return (
    <button type="button" onClick={onClick} className="link62" {...props}>
      {children}
    </button>
  )
}
function ChannelMarks({ list, t }) {
  return (
    <span className="channelmarks">
      {list.map((k) => (
        <span key={k} title={chName(k, t)} aria-label={chName(k, t)}>
          <Icon Icon={destinations[k][0]} tone={destinations[k][1]} small />
        </span>
      ))}
    </span>
  )
}
function Switch({ label, checked, onChange }) {
  return (
    <button
      type="button"
      className="switch62"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      onClick={() => onChange(!checked)}
    >
      <i />
    </button>
  )
}
function Footer({ cancel, action, disabled = false }) {
  return (
    <div className="bottomBar">
      {cancel}
      <button className="primary" disabled={disabled}>
        {action}
        <ArrowRight />
      </button>
    </div>
  )
}
function Checks({ list, ids, change, c }) {
  const { ServiceIcon } = c
  return (
    <div className="check62">
      {list.map((m) => (
        <label key={m.id}>
          <input type="checkbox" checked={ids.includes(m.id)} onChange={() => change(toggle(ids, m.id))} />
          <ServiceIcon m={m} />
          <span>{m.name}</span>
        </label>
      ))}
    </div>
  )
}
function SelectBox({ label, children, value, onChange, number = false }) {
  return (
    <label className="field62">
      <span>{label}</span>
      <select value={value} onChange={(e) => onChange(number ? +e.target.value : e.target.value)}>
        {children}
      </select>
    </label>
  )
}
function RuleForm({ c, rule, close, store, remove }) {
  const { t, a, items, Sheet } = c
  const [r, set] = useState(() =>
    rule
      ? { ...rule, ids: rule.ids.filter((id) => items.some((m) => m.id === id)) }
      : {
          ...ruleDefaults(),
          name: '',
          ids: items.slice(0, 1).map((m) => m.id),
          channels: Object.keys(destinations)
            .filter((k) => a.config[k].on)
            .slice(0, 1),
        },
  )
  const [deleting, ask] = useState(false)
  const patch = (k, value) => set({ ...r, [k]: value })
  const empty = !r.ids.length || !enabled(a, r).length
  if (deleting)
    return (
      <Sheet title={t.removeSure} close={close} small>
        <p>{r.name}</p>
        <div className="bottomBar">
          <button className="secondary" onClick={() => ask(false)}>
            {t.cancel}
          </button>
          <button className="danger62" onClick={remove}>
            {t.removeRule}
          </button>
        </div>
        {c.problem && (
          <p className="warning" role="alert">
            {c.problem}
          </p>
        )}
      </Sheet>
    )
  return (
    <Sheet title={rule ? t.editRule : t.makeRule} close={close}>
      <form
        className="form62"
        onSubmit={(e) => {
          e.preventDefault()
          if (empty || !r.name.trim()) return
          store({
            ...r,
            id: r.id || newId(),
            name: r.name.trim(),
          })
        }}
      >
        <label>
          {t.ruleName}
          <input
            maxLength={48}
            required
            value={r.name}
            onChange={(e) => patch('name', e.target.value)}
            placeholder={t.rule1}
          />
        </label>
        <fieldset>
          <legend>{t.monitors}</legend>
          <Checks c={c} list={items} ids={r.ids} change={(ids) => patch('ids', ids)} />
        </fieldset>
        <div className="cols62">
          <SelectBox label={t.trigger} value={r.type} onChange={(v) => patch('type', v)}>
            <option value="down">{t.outage}</option>
            <option value="slow">{t.slow}</option>
          </SelectBox>
          <SelectBox
            label={r.type === 'down' ? t.checksMissed : t.checksSlow}
            number
            value={r.count}
            onChange={(v) => patch('count', v)}
          >
            {options([1, 2, 3, 4, 5])}
          </SelectBox>
          {r.type === 'slow' && (
            <label className="field62">
              {t.limitMS}
              <input
                required
                type="number"
                min="50"
                max="90000"
                value={r.ms}
                onChange={(e) => patch('ms', +e.target.value)}
              />
            </label>
          )}
        </div>
        <fieldset>
          <legend>{t.receivers}</legend>
          <div className="check62">
            {Object.keys(destinations).map((k) => (
              <label key={k} className={!a.config[k].on ? 'muted' : ''}>
                <input
                  type="checkbox"
                  checked={r.channels.includes(k)}
                  disabled={!a.config[k].on && !r.channels.includes(k)}
                  onChange={() => patch('channels', toggle(r.channels, k))}
                />
                {chName(k, t)}
                {!a.config[k].on && <span> · {t.channelOff}</span>}
              </label>
            ))}
          </div>
        </fieldset>
        <details className="more62">
          <summary>
            <Settings2 />
            {t.recoveryOptions}
            <ChevronDown />
          </summary>
          <div className="cols62">
            {' '}
            <SelectBox label={t.checksBack} number value={r.back} onChange={(v) => patch('back', v)}>
              {options([1, 2, 3, 4, 5])}
            </SelectBox>
            <SelectBox label={t.repeatEvery} number value={r.repeat} onChange={(v) => patch('repeat', v)}>
              <option value="0">{t.onceOnly}</option>
              {options([15, 30, 60, 120], null, ' min')}
            </SelectBox>
          </div>
          <label className="line62">
            <input type="checkbox" checked={r.recover} onChange={() => patch('recover', !r.recover)} />
            {t.onRecovery}
          </label>
        </details>
        {empty && (
          <p className="warning" role="alert">
            {t.noRoutes}
          </p>
        )}
        <Footer
          cancel={
            rule ? (
              <Link
                className="delete62"
                onClick={() => ask(true)}
                aria-label={t.removeRule}
                title={t.removeRule}
              >
                <Trash2 />
                {t.removeRule}
              </Link>
            ) : (
              <Link onClick={close}>{t.cancel}</Link>
            )
          }
          action={rule ? t.save : t.makeRule}
          disabled={empty || !r.name.trim()}
        />
      </form>
      {c.problem && (
        <p className="warning" role="alert">
          {c.problem}
        </p>
      )}
    </Sheet>
  )
}
// Deliberately illustrative, without fabricated live traffic or remote events.
function Signal({ r, t }) {
  const id = useId().replaceAll(':', '')
  const total = r.count + r.back + 5,
    points = Array.from({ length: total }, (_, i) => {
      const failing = i >= 3 && i < 3 + r.count
      return {
        x: 18 + (i * 364) / (total - 1),
        y: failing ? 79 + (i % 2) * 4 : [31, 24, 33, 26, 28][i % 5],
        failing,
      }
    })
  const path = (start, end) =>
    points
      .slice(start, end)
      .map(({ x, y }, i) => (i ? 'L' : 'M') + x + ' ' + y)
      .join(' ')
  const left = points[3].x - 182 / (total - 1),
    right = points[3 + r.count].x - 182 / (total - 1)
  const color = r.type === 'slow' ? 'var(--amber)' : 'var(--red)'
  return (
    <svg className="signal62" viewBox="0 0 400 111" role="img" aria-label={t.signal}>
      <defs>
        <linearGradient id={id + 'area'} x2="0" y2="1">
          <stop stopColor="var(--mint)" stopOpacity=".2" />
          <stop offset="1" stopColor="var(--mint)" stopOpacity="0" />
        </linearGradient>
        <linearGradient id={id + 'line'}>
          <stop offset={left / 400} stopColor="var(--mint)" />
          <stop offset={left / 400} stopColor={color} />
          <stop offset={right / 400} stopColor={color} />
          <stop offset={right / 400} stopColor="var(--mint)" />
        </linearGradient>
        <pattern id={id + 'grid'} width="12" height="12" patternUnits="userSpaceOnUse">
          <circle cx="5" cy="5" r=".85" fill="var(--muted)" opacity=".27" />
        </pattern>
      </defs>
      <rect width="400" height="110" fill={'url(#' + id + 'grid)'} />
      <path d={path(0) + ' L382 109 H18 Z'} fill={'url(#' + id + 'area)'} />
      <rect x={left} y="5" width={right - left} height="98" fill={color} opacity=".08" rx="3" />
      {[left, right].map((x) => (
        <path key={x} d={'M' + x + ' 5v99'} stroke={color} opacity=".5" strokeDasharray="3 4" />
      ))}
      <path
        d={path(0)}
        stroke={'url(#' + id + 'line)'}
        strokeLinejoin="round"
        strokeWidth="2.3"
        fill="none"
      />
      {points.map(({ x, y, failing }, i) => {
        const emphasis = i === r.count + 2 || i === r.count + 2 + r.back
        const ink = failing ? color : 'var(--mint)'
        return (
          <g key={i}>
            {emphasis && <circle cx={x} cy={y} r="11" fill={ink} opacity=".2" />}
            <circle
              cx={x}
              cy={y}
              r={emphasis ? 5 : 3.25}
              stroke={ink}
              strokeWidth="2"
              fill={emphasis ? ink : 'var(--surface)'}
            />
          </g>
        )
      })}
    </svg>
  )
}
function Simulation({ r, c, onTest, onEdit }) {
  const { t, a, items } = c
  const ready = r.on && enabled(a, r).length && shown(items, r.ids).some((m) => !m.paused)
  return (
    <section className="surface sim62">
      <div className="flex62">
        <span className="caption">
          <FlaskConical />
          {t.sim}
        </span>
        <Link onClick={onEdit}>
          <Pencil />
          {t.edit}
        </Link>
      </div>
      <h2>{r.name}</h2>
      <Signal key={r.id} r={r} t={t} />
      <div className="trace62">
        <div>
          <Icon type={r.type} small />
          <div>
            <strong>{kindName(r, t)}</strong>
            <small>
              {r.type === 'slow' ? t.checksSlow : t.checksMissed} · {r.count}
              {r.repeat > 0 ? ' · ' + r.repeat + ' min' : ''}
            </small>
          </div>
        </div>
        <div>
          <Icon type="up" small />
          <div>
            <strong>{t.restored}</strong>
            <small>
              {t.checksBack} · {r.back}
              {!r.recover ? ' · ' + t.quiet : ''}
            </small>
          </div>
        </div>
      </div>
      <button className="secondary" disabled={!ready} onClick={onTest}>
        <Play />
        {t.tryRule}
      </button>
      {!ready && <small>{t.noEnabled}</small>}
    </section>
  )
}
function ChannelForm({ c, k, close }) {
  const { t, put, a, Sheet } = c
  const initial = a.config[k]
  const [value, change] = useState(k === 'email' ? c.email : '')
  const [lang, choose] = useState(initial.lang || c.l)
  async function commit(on) {
    if (await put('channel', { id: k, channel: { on, value: value.trim(), lang } })) close()
  }
  return (
    <Sheet title={chName(k, t)} close={close} small>
      <form
        className="form62"
        onSubmit={(e) => {
          e.preventDefault()
          commit(true)
        }}
      >
        <p>{k === 'email' ? (c.mail ? t.verifiedOnly : t.mailDisabled) : t.secretHint}</p>
        <label>
          {k === 'telegram' ? t.telegramHint : k === 'email' ? t.destination : t.endpoint}
          <input
            type={k === 'email' ? 'email' : 'password'}
            autoComplete="new-password"
            readOnly={k === 'email'}
            required
            maxLength={1024}
            placeholder={initial.value || (k === 'telegram' ? '123456:••••/987654' : 'https://…')}
            value={value}
            onChange={(e) => change(e.target.value)}
          />
        </label>
        <SelectBox label={t.noticeLanguage} value={lang} onChange={choose}>
          {options(languages, (v) => langs[languages.indexOf(v)])}
        </SelectBox>
        <Footer
          action={initial.on ? t.save : t.connect}
          disabled={!value.trim() || (k === 'email' && !c.mail)}
          cancel={
            initial.on ? (
              <Link className="delete62" onClick={() => commit(false)}>
                {t.disconnect}
              </Link>
            ) : (
              <Link onClick={close}>{t.cancel}</Link>
            )
          }
        />
      </form>
      {c.problem && (
        <p className="warning" role="alert">
          {c.problem}
        </p>
      )}
    </Sheet>
  )
}
function WindowForm({ c, close, slot }) {
  const { t, items, Sheet, visible, a, put } = c
  const [w, set] = useState(
    () =>
      slot || {
        start: nextSlot(),
        id: newId(),
        ids: items.slice(0, 1).map((m) => m.id),
        name: '',
        mins: 30,
        announce: false,
      },
  )
  const patch = (k, v) => set({ ...w, [k]: v })
  const possible = shown(visible, w.ids).length > 0
  return (
    <Sheet title={t.newWindow} close={close}>
      <form
        className="form62"
        onSubmit={(e) => {
          e.preventDefault()
          if (!w.ids.length) return
          const fresh = { ...w, name: w.name?.trim(), announce: w.announce && possible }
          put('maintenance', { slot: fresh }).then((ok) => {
            if (ok) close()
          })
        }}
      >
        <label>
          {t.nameWindow}
          <input
            maxLength={56}
            required={!slot || !!slot.name}
            value={w.name || ''}
            placeholder={t.windowTitle}
            onChange={(e) => patch('name', e.target.value)}
          />
        </label>
        <div className="cols62">
          <label className="field62">
            {t.startsAt}
            <input
              required
              type="datetime-local"
              min={currentDate()}
              value={w.start}
              onChange={(e) => patch('start', e.target.value)}
            />
          </label>
          <label className="field62">
            {t.mins}
            <input
              type="number"
              required
              min="5"
              max="1440"
              value={w.mins}
              onChange={(e) => patch('mins', +e.target.value)}
            />
          </label>
        </div>
        <fieldset>
          <legend>{t.monitors}</legend>
          <Checks list={items} ids={w.ids} change={(ids) => patch('ids', ids)} c={c} />
        </fieldset>
        <label className="line62">
          <input
            type="checkbox"
            checked={w.announce && possible}
            disabled={!possible}
            onChange={() => patch('announce', !w.announce)}
          />
          {t.announce}
        </label>
        <small>{t.publicOnly}</small>
        <Footer
          cancel={<Link onClick={close}>{t.cancel}</Link>}
          disabled={!w.ids.length || (!w.name?.trim() && (!slot || !!slot.name))}
          action={slot ? t.save : t.schedule}
        />
      </form>
      {c.problem && (
        <p className="warning" role="alert">
          {c.problem}
        </p>
      )}
    </Sheet>
  )
}
function History({ c, mini, inspect }) {
  const { t, a, go } = c,
    [filter, by] = useState('all')
  const logs = mini
    ? a.logs.slice(0, 3)
    : a.logs.filter((m) => filter === 'all' || m.channels.includes(filter))
  return (
    <section className="surface history62">
      <div className="flex62">
        <h2>{mini ? t.recentLog : t.history}</h2>
        {mini ? (
          <Link onClick={() => go('alertas', 'history')}>
            {t.fullLog}
            <ArrowRight />
          </Link>
        ) : (
          <select value={filter} onChange={(e) => by(e.target.value)} aria-label={t.filterBy}>
            <option value="all">{t.all}</option>
            {options(Object.keys(destinations), (k) => chName(k, t))}
          </select>
        )}
      </div>
      {!logs.length && <p>{t.emptyLog}</p>}
      {logs.map((m) => (
        <button className="log62" key={m.key} onClick={() => inspect(m)}>
          <Icon type={m.kind} small />
          <span>
            <b>{m.title || serviceText(c, [m.id]) || t.monitor}</b>{' '}
            <small>
              {m.kind === 'test' ? t.testEvent : t[types[m.kind][1]]}
              <span className="compactState62">
                {' '}
                · {chName(m.channels[0], t)} · {t[m.state]}
              </span>
            </small>
          </span>
          <ChannelMarks list={m.channels} t={t} />
          <span className={'sent62 ' + m.state}>
            {m.state === 'sent' ? <CheckCheck /> : m.state === 'queued' ? <Clock3 /> : <TriangleAlert />}
            {t[m.state]}
          </span>
          <time>
            {new Intl.DateTimeFormat(c.l, { day: 'numeric', month: 'short', timeZone: 'UTC' }).format(
              m.created * 1000,
            )}
            <br />
            {m.time} UTC
          </time>
          <ChevronRight />
        </button>
      ))}
    </section>
  )
}
function TestDialog({ c, r, entry, close, record }) {
  const { t, Sheet, a } = c
  const choices = r ? shown(c.items, r.ids).filter((m) => !m.paused) : []
  const [id, select] = useState(choices[0]?.id || entry?.id)
  const [receipt, show] = useState(entry)
  const channelList = receipt ? receipt.channels : enabled(a, r)
  const delivery = (k) =>
    receipt &&
    a.logs.find((v) =>
      receipt.key
        ? v.key === receipt.key
        : v.kind === 'test' &&
          v.rule === r.id &&
          v.id === id &&
          +v.key > receipt.after &&
          v.channels.includes(k),
    )
  const states = channelList.map((k) => delivery(k)?.state || 'queued')
  const result = receipt && {
    ...receipt,
    key: delivery('email')?.key || receipt.key,
    state: states.includes('failed') ? 'failed' : states.includes('queued') ? 'queued' : 'sent',
  }
  const hasMail = channelList.includes('email')
  const m = c.items.find((x) => x.id === id)
  const preview = () => {
    const kind =
      result.kind === 'test'
        ? 'test'
        : result.kind === 'down'
          ? 'internal'
          : result.kind === 'up'
            ? 'back'
            : result.kind
    c.go('correos', kind + '/' + result.key)
  }
  return (
    <Sheet small title={result ? (entry ? t.delivery : t.result) : t.tryRule} close={close}>
      <div className="stack62">
        {result ? (
          <div className="success62">
            {result.state === 'queued' ? (
              <Icon Icon={Clock3} tone="amber" />
            ) : (
              <Icon type={result.state === 'failed' ? 'down' : 'up'} />
            )}
            <div>
              <b>
                {t[result.state]} · {result.time} UTC
              </b>
              <p>{result.title || serviceText(c, [result.id])}</p>
            </div>
          </div>
        ) : (
          <>
            <h3>{r.name}</h3>
            <SelectBox label={t.monitor} value={id} onChange={select}>
              {choices.map((x) => (
                <option key={x.id} value={x.id}>
                  {x.name}
                </option>
              ))}
            </SelectBox>
          </>
        )}
        <div className="miniBox62">
          {channelList.map((k) => (
            <div className="flex62" key={k}>
              <Icon Icon={destinations[k][0]} tone={destinations[k][1]} small />
              <div className="grow62">
                <b>{chName(k, t)}</b>
                <small>{result ? t[delivery(k)?.state || result.state] : a.config[k].value}</small>
              </div>
              {delivery(k)?.state === 'sent' && <CircleCheck size={18} className="mint" />}
            </div>
          ))}
        </div>
        {result && !hasMail && (
          <div className="chat62">
            <b>
              {c.name} · {result.kind === 'test' ? t.testEvent : t[types[result.kind][1]]}
            </b>
            <p>
              {result.title || serviceText(c, [id])} · {m?.host}
            </p>
          </div>
        )}
        <small>{result ? t.historyHint : t.testNotice}</small>
        {!result ? (
          <button
            className="primary"
            onClick={() => {
              record(id).then((ok) => {
                if (ok)
                  show({
                    key: '',
                    after: Number(a.logs[0]?.key || 0),
                    id,
                    channels: channelList,
                    kind: 'test',
                    state: 'queued',
                    time: new Date().toISOString().slice(11, 16),
                  })
              })
            }}
          >
            <Send />
            {t.sendTest}
          </button>
        ) : hasMail ? (
          <button className="primary" onClick={preview}>
            <Mail />
            {t.receipt}
          </button>
        ) : (
          <button className="primary" onClick={close}>
            {t.close}
          </button>
        )}
      </div>
      {c.problem && (
        <p className="warning" role="alert">
          {c.problem}
        </p>
      )}
    </Sheet>
  )
}
const tabs = [
  ['rules', SlidersHorizontal],
  ['channels', Radio],
  ['maintenance', CalendarClock],
  ['history', Clock3],
]
export function AlertCenter(c) {
  const { t, a, items, go, subroute, l } = c
  const [dialog, setDialog] = useState(null),
    [selected, select] = useState(a.rules[0]?.id),
    [cancel, confirm] = useState('')
  useEffect(() => {
    show(null)
    confirm('')
  }, [subroute])
  function show(d) {
    setDialog(d ? { ...d, put: c.put } : null)
  }
  if (dialog) c = { ...c, put: dialog.put }
  const { put } = c
  const tab = tabs.some((x) => x[0] === subroute) ? subroute : 'rules'
  const current = a.rules.find((r) => r.id === selected) || a.rules[0]
  const patch = (id, o) => put('rule', { rule: { ...a.rules.find((r) => r.id === id), ...o } })
  const close = () => {
    show(null)
    c.clear()
  }
  const manage = (r) => show({ type: 'form', rule: r })
  const history = (mini) => (
    <History c={c} mini={mini} key={String(mini)} inspect={(entry) => show({ type: 'test', entry })} />
  )
  return (
    <div className="hub62">
      <Heading c={c} title={t.notices}>
        <button className="secondary" onClick={() => go('correos')}>
          <Mail />
          {t.showMails}
        </button>
        {tab === 'maintenance' ? (
          <button className="primary" onClick={() => show({ type: 'window' })} disabled={!items.length}>
            <Plus />
            {t.schedule}
          </button>
        ) : (
          <button className="primary" onClick={() => (items.length ? manage(null) : go('monitores'))}>
            <Plus />
            {items.length ? t.makeRule : t.add}
          </button>
        )}
      </Heading>
      <nav className="tabs62" aria-label={t.notices}>
        {tabs.map(([k, I]) => (
          <a
            key={k}
            href={c.slug('alertas') + (k === 'rules' ? '' : '/' + k)}
            aria-current={tab === k ? 'page' : undefined}
          >
            <I />
            {t[k]}
            {k === 'rules' && <b>{a.rules.length}</b>}
          </a>
        ))}
      </nav>
      {tab === 'rules' && (
        <>
          {current ? (
            <div className="split62">
              <section className="surface ruleList62">
                <div className="flex62">
                  <h2>{t.rulesTitle}</h2>
                  <span className="pill62" title={t.active}>
                    <i />
                    {
                      a.rules.filter(
                        (x) => x.on && enabled(a, x).length && shown(items, x.ids).some((m) => !m.paused),
                      ).length
                    }{' '}
                    / {a.rules.length}
                  </span>
                </div>
                <div className="items62">
                  {a.rules.map((r) => {
                    const picked = r.id === current.id,
                      live = enabled(a, r)
                    return (
                      <div
                        className={'rule62' + (picked ? ' picked' : '') + (r.on ? '' : ' mutedRule')}
                        key={r.id}
                      >
                        <button className="pick62" aria-pressed={picked} onClick={() => select(r.id)}>
                          <Icon
                            type={r.on ? r.type : undefined}
                            Icon={BellOff}
                            tone={r.on ? undefined : 'dim62'}
                          />
                          <span className="ruleName62">
                            <b>{r.name}</b>
                            <small>{serviceText(c, r.ids) || t.noData}</small>
                          </span>
                          <span className="ruleInfo62">
                            <ChannelMarks t={t} list={live} />
                            <small>{!r.on ? t.offRule : !live.length ? t.quiet : kindName(r, t)}</small>
                          </span>
                        </button>
                        <Switch
                          label={t.onOff + ' · ' + r.name}
                          checked={r.on}
                          onChange={(on) => patch(r.id, { on })}
                        />
                        <button
                          className="icon edit62"
                          onClick={() => manage(r)}
                          title={t.editRule}
                          aria-label={t.editRule + ' · ' + r.name}
                        >
                          <Pencil size={15} />
                        </button>
                      </div>
                    )
                  })}
                </div>
              </section>
              <Simulation
                r={current}
                c={c}
                onTest={() => show({ type: 'test', rule: current })}
                onEdit={() => manage(current)}
              />
            </div>
          ) : (
            <div className="surface empty">
              <Bell />
              <p>{items.length ? t.noRules : t.addServices}</p>
              <button className="primary" onClick={() => (items.length ? manage(null) : go('monitores'))}>
                <Plus />
                {items.length ? t.makeRule : t.add}
              </button>
            </div>
          )}
          {history(true)}
        </>
      )}
      {tab === 'channels' && (
        <>
          <p>{t.channelHelp}</p>
          <div className="channels62">
            {Object.keys(destinations)
              .map((k) => [k, a.config[k]])
              .map(([k, o]) => (
                <button key={k} className="surface setup62" onClick={() => show({ type: 'channel', k })}>
                  <div className="flex62">
                    <Icon Icon={destinations[k][0]} tone={destinations[k][1]} />
                    <span className={o.on ? 'pill62' : 'muted'}>
                      {o.on && <i />}
                      {o.on ? t.connected : t.channelOff}
                    </span>
                  </div>
                  <h2>{chName(k, t)}</h2>
                  <p>{o.on ? o.value : '—'}</p>
                  <span className="link62">
                    {o.on ? t.changes : t.connect}
                    <ArrowRight />
                  </span>
                </button>
              ))}
          </div>
          <small className="sample62">
            <ShieldCheck />
            {t.channelSafety}
          </small>
        </>
      )}
      {tab === 'maintenance' && (
        <>
          <p>{t.windowHelp}</p>
          <div className="slots62">
            {a.slots.map((w) => (
              <section key={w.id} className="surface slot62">
                <Icon type="maint" />
                <div className="grow62">
                  <h3>{w.name || t.windowTitle}</h3>
                  <p>
                    {day(w.start, l)} · {w.mins} min
                  </p>
                  <small>
                    {serviceText(c, w.ids)} · {w.announce ? t.autoPublic : t.readOnly}
                  </small>
                </div>
                {cancel === w.id ? (
                  <div className="confirm62">
                    <strong>{t.confirmStop}</strong>
                    <Link onClick={() => confirm('')}>{t.cancelAction}</Link>
                    <Link
                      className="delete62"
                      onClick={() => {
                        put('maintenance-delete', { id: w.id })
                        confirm('')
                      }}
                    >
                      {t.stopWindow}
                    </Link>
                  </div>
                ) : (
                  <div className="slotActions">
                    {w.announce && (
                      <Link onClick={() => go('correos', 'maint/' + w.id)}>
                        <Mail />
                        {t.receipt}
                      </Link>
                    )}
                    <button
                      className="icon"
                      onClick={() => show({ type: 'window', slot: w })}
                      aria-label={t.edit}
                    >
                      <Pencil size={16} />
                    </button>
                    <button className="icon" onClick={() => confirm(w.id)} aria-label={t.stopWindow}>
                      <Trash2 size={16} />
                    </button>
                  </div>
                )}
              </section>
            ))}
            {!a.slots.length && (
              <div className="surface empty">
                <CalendarClock />
                <p>{t.noWindows}</p>
              </div>
            )}
          </div>
        </>
      )}
      {tab === 'history' && history(false)}
      <div className="foot62">
        <span>
          <Globe2 />
          {t.subscriberView}
        </span>
        <Link onClick={() => go('publica')}>
          {t.publicPage}
          <ArrowUpRight />
        </Link>
      </div>
      {!dialog && c.problem && (
        <p className="warning" role="alert">
          {c.problem}
        </p>
      )}
      {dialog?.type === 'form' && (
        <RuleForm
          c={c}
          rule={dialog.rule}
          store={async (r) => {
            if (await put('rule', { rule: r })) {
              select(r.id)
              close()
              go('alertas')
            }
          }}
          close={close}
          remove={async () => {
            if (await put('rule-delete', { id: dialog.rule.id })) close()
          }}
        />
      )}
      {dialog?.type === 'test' && (
        <TestDialog
          c={c}
          entry={dialog.entry}
          r={dialog.rule}
          close={close}
          record={(id) => put('test', { id: dialog.rule.id, target: id })}
        />
      )}
      {dialog?.type === 'channel' && <ChannelForm c={c} k={dialog.k} close={close} />}
      {dialog?.type === 'window' && <WindowForm c={c} slot={dialog.slot} close={close} />}
    </div>
  )
}
const templates = ['down', 'up', 'maint', 'confirm', 'internal', 'slow', 'back', 'invite', 'test']
const labelOf = (kind, t) => t[types[kind][1]]
const sampleEmail = 'alex@example.com'
const publicIDs = (c) => c.visible.map((m) => m.id)
function subDefaults(c) {
  return { email: '', lang: c.l, ids: publicIDs(c), updates: true, maint: true }
}
function MailBody({ c, kind, narrow, item }) {
  const { t, l } = c
  const { value: mail, error } = c.useResource(
    c.path + '/preview?' + new URLSearchParams({ kind, item: item || '', lang: l }),
  )
  if (error) return <p role="alert">{t.failure}</p>
  if (!mail) return <div className="stack62" aria-busy="true" />
  return (
    <article className={'envelope62 ' + (narrow ? 'narrow62' : '')}>
      <div className="metadata62">
        <div>
          <span className="mailStamp62">
            <Mail />
          </span>
          <div>
            <b>{c.name} · StatusDrop</b>
            <small>{mail.subject}</small>
          </div>
        </div>
      </div>
      <iframe
        className="letterFrame"
        tabIndex={-1}
        title={t.msgPreview}
        sandbox="allow-same-origin"
        srcDoc={mail.body}
        onLoad={(e) => {
          const node = e.currentTarget
          const doc = node.contentDocument
          if (!doc) return
          const resize = () => {
            node.style.height = doc.body.offsetHeight + 'px'
          }
          resize()
          new ResizeObserver(resize).observe(doc.body)
        }}
      />
    </article>
  )
}
export function EmailGallery(c) {
  const { t, subroute, go } = c
  const [kind, item] = subroute.split('/'),
    picked = templates.includes(kind) ? kind : 'down'
  const [narrow, size] = useState(false)
  const display = (k) => (
    <button
      key={k}
      className={'mailType62' + (picked === k ? ' current62' : '')}
      aria-current={picked === k ? 'page' : undefined}
      onClick={() => go('correos', k)}
    >
      <Icon type={k} small />
      <span>{labelOf(k, t)}</span>
      <ChevronRight />
    </button>
  )
  return (
    <div className="mailHub62">
      <Heading c={c} title={t.inbox}>
        <Link onClick={() => go('alertas')}>
          <ArrowLeft />
          {t.notices}
        </Link>
        <button className="primary" onClick={() => go('publica')}>
          <Globe />
          {t.subscriberView}
        </button>
      </Heading>
      <div className="mailSplit62">
        <div>
          <div className="mailPick62">
            <Icon type={picked} small />
            <select aria-label={t.letters} value={picked} onChange={(e) => go('correos', e.target.value)}>
              {[templates.slice(0, 4), templates.slice(4)].map((keys, i) => (
                <optgroup key={i} label={i ? t.audienceTeam : t.audienceSub}>
                  {keys.map((k) => (
                    <option value={k} key={k}>
                      {labelOf(k, t)} · {i ? t.team : t.audienceSub}
                    </option>
                  ))}
                </optgroup>
              ))}
            </select>
          </div>
          <nav className="mailNav62 surface" aria-label={t.letters}>
            <span className="caption">{t.audienceSub}</span>
            {templates.slice(0, 4).map(display)}
            <span className="caption">{t.audienceTeam}</span>
            {templates.slice(4).map(display)}
          </nav>
          <small className="sample62">
            <ShieldCheck />
            {t.previewHint}
          </small>
        </div>
        <section className="surface mailPreview62">
          <div className="flex62">
            <span>
              <Inbox />
              {t.mailbox}
            </span>
            <div className="segments">
              {[
                [Monitor, t.desktop],
                [Smartphone, t.phone],
              ].map(([I, label], i) => (
                <button
                  key={label}
                  aria-pressed={!!i === narrow}
                  onClick={() => size(!!i)}
                  title={label}
                  aria-label={label}
                >
                  <I size={16} />
                </button>
              ))}
            </div>
          </div>
          <MailBody key={picked} c={c} kind={picked} item={item} narrow={narrow} />
        </section>
      </div>
    </div>
  )
}
function FormSubscription({ c, manage }) {
  const { t, a, put, visible, go } = c
  const [s, update] = useState(() => {
    const data = manage ? a.sub : subDefaults(c)
    return { ...data, ids: data.ids.filter((id) => publicIDs(c).includes(id)) }
  })
  const patch = (k, v) => update({ ...s, [k]: v })
  const empty = !s.ids.length || (!s.updates && !s.maint)
  function submit(e) {
    e.preventDefault()
    if (empty) return
    put(manage ? 'save' : 'subscribe', { ...s, email: s.email.trim() })
  }
  return (
    <form className="form62 readerForm62" onSubmit={submit}>
      <div>
        <h1>{manage ? t.manageSub : t.subscribeTitle}</h1>
        <p>{manage ? s.email : t.subscribeLead}</p>
      </div>
      {!manage && (
        <label>
          {t.email}
          <input
            type="email"
            required
            value={s.email}
            autoComplete="off"
            onChange={(e) => patch('email', e.target.value)}
            maxLength="120"
            placeholder={sampleEmail}
          />
        </label>
      )}
      <fieldset>
        <legend>{t.serviceList}</legend>
        <Checks c={c} list={visible} ids={s.ids} change={(v) => patch('ids', v)} />
      </fieldset>
      <fieldset className="events62">
        <legend>{t.events}</legend>
        {['updates', 'maint'].map((k) => (
          <label className="line62" key={k}>
            <input type="checkbox" checked={s[k]} onChange={(e) => patch(k, e.target.checked)} />
            {k === 'updates' ? t.updates : t.planned}
          </label>
        ))}
      </fieldset>
      <SelectBox label={t.noticeLanguage} value={s.lang} onChange={(v) => patch('lang', v)}>
        {options(languages, (v) => langs[languages.indexOf(v)])}
      </SelectBox>
      {empty && <p className="warning">{t.needCheck}</p>}
      <button className="primary" disabled={empty || c.busy}>
        {manage ? t.save : t.subscribeBtn}
        <ArrowRight />
      </button>
      {manage && (
        <Link className="delete62" onClick={() => go('cancel')}>
          {t.removeSub}
        </Link>
      )}
    </form>
  )
}
export function MaintenanceNotice({ c }) {
  const { a, l, t, visible } = c
  const slot = a.slots.find((w) => w.announce && shown(visible, w.ids).length)
  if (!slot) return null
  return (
    <div className="boardMaintenance62">
      <Icon type="maint" small />
      <div>
        <b>{t.planned}</b>
        <small>
          {shown(visible, slot.ids)
            .map((m) => m.name)
            .join(' · ')}{' '}
          · {day(slot.start, l)} · {slot.mins} min
        </small>
      </div>
    </div>
  )
}

export function ReaderFlow(c) {
  const { t, Mark, Logo, prefs, api, space, stage, token } = c
  const [sub, update] = useState(null)
  const [error, fail] = useState('')
  const [busy, lock] = useState(false)
  const [step, set] = useState(stage)
  const home = () => (location.hash = '')
  const go = (next) => (location.hash = '/' + next + (token ? '/' + token : ''))
  const put = async (action, payload = {}) => {
    if (busy) return
    fail('')
    lock(true)
    try {
      const result = await api('/api/subscriptions/' + space + '/' + action, { ...payload, token })
      if (action === 'subscribe') {
        set('pending')
        update(payload)
      }
      if (action === 'confirm') location.replace('#/ok/' + result.token)
      if (action === 'manage' || action === 'save') {
        update(result)
        if (action === 'save') set('saved')
      }
      if (action === 'cancel') location.replace('#/cancelled')
    } catch (e) {
      fail(e.message === 'denied' ? t.linkExpired : e.message === 'invalid' ? t.invalidData : t.failure)
    } finally {
      lock(false)
    }
  }
  useEffect(() => {
    if (['manage', 'cancel', 'ok'].includes(stage)) put('manage')
  }, [stage, token])
  const button = (label, fn) => (
    <button className="primary" disabled={busy} onClick={fn}>
      {label}
      <ArrowRight />
    </button>
  )
  const info = (type, title, desc, actions) => (
    <div className="step62">
      <Icon type={type} />
      <h1>{title}</h1>
      <p>{desc}</p>
      {actions}
    </div>
  )
  function content() {
    if (step === 'cancelled') return info('up', t.cancelled, t.cancelledInfo, button(t.viewBoard, home))
    if (step === 'pending')
      return info(
        'confirm',
        t.checkMail,
        <>
          {t.waitingText} <strong>{sub.email}</strong>
        </>,
        <>
          {button(t.viewBoard, home)}
          <Link onClick={() => set('subscribe')}>{t.changeAddress}</Link>
        </>,
      )
    if (error === t.linkExpired) return info('internal', t.unavailable, error, button(t.viewBoard, home))
    if (step === 'confirm')
      return info(
        'confirm',
        t.confirmTitle,
        t.confirmInfo,
        button(t.confirmIt, () => put('confirm')),
      )
    if (!sub && step !== 'subscribe')
      return (
        <div className="step62" aria-busy={busy}>
          {busy ? '…' : button(t.viewBoard, home)}
        </div>
      )
    if (step === 'cancel')
      return info(
        'internal',
        t.cancelTitle,
        t.cancelInfo,
        <>
          <button className="danger62" disabled={busy} onClick={() => put('cancel')}>
            {t.removeSub}
          </button>
          <Link onClick={() => go('manage')}>{t.cancelAction}</Link>
        </>,
      )
    if (step === 'ok' || step === 'saved')
      return info(
        'up',
        step === 'ok' ? t.okTitle : t.saved,
        <>
          {t.okBody}
          <br />
          <strong>{sub.email}</strong>
        </>,
        <>
          {button(t.viewBoard, home)}
          <Link onClick={() => (step === 'saved' ? set('manage') : go('manage'))}>
            <Settings2 />
            {t.manageSub}
          </Link>
        </>,
      )
    return <FormSubscription c={{ ...c, a: { sub }, busy, put, go }} manage={step === 'manage'} />
  }
  return (
    <div className="reader62">
      {prefs}
      <main>
        <section className="surface readerCard62">
          <div className="brand62">
            <Mark />
            {c.name}
            <span className="traceIcon62">
              <Activity />
            </span>
          </div>
          {error && error !== t.linkExpired && (
            <p role="alert" className="warning">
              {error}
            </p>
          )}
          {content()}
        </section>
        <div className="readBottom62">
          <Logo />
          <Link onClick={home}>
            <ArrowLeft />
            {t.publicPage}
          </Link>
        </div>
      </main>
    </div>
  )
}
