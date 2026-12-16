import React, { useContext, useState, useRef, useEffect, useLayoutEffect, createContext } from 'react'

import {
  Activity,
  ChevronDown,
  ChevronsUpDown,
  Check,
  CircleCheck,
  RotateCcw,
  Sun,
  Moon,
  Globe2,
  Palette,
  SlidersHorizontal,
  Layers,
  Upload,
  Undo2,
  Redo2,
  Eye,
  EyeOff,
  MoreHorizontal,
  GripVertical,
  ArrowUp,
  ArrowDown,
  Trash2,
  Plus,
  Monitor,
  Smartphone,
  Maximize2,
  Minimize2,
  Copy,
  Mail,
  LockKeyhole,
  PanelTop,
  Bell,
  Clock3,
  TriangleAlert,
  CalendarClock,
  KeyRound,
  Video,
  Braces,
  Cloud,
  HardDrive,
  Server,
  CreditCard,
  X,
  ArrowLeft,
  ArrowRight,
  Pencil,
  ExternalLink,
  Paintbrush,
} from 'lucide-react'
import { artwork, covers } from './art.js'
import { translator, languages } from './copy.js'
import { createPortal } from 'react-dom'
import { Rss, LoaderCircle } from 'lucide-react'
import designerCSS from './style.css'
const range = [7, 30, 90]
const colors = ['#8B7CFF', '#478DFF', '#16BAD4', '#24C89A', '#F5AD45', '#FF7765', '#E66CA7']
const ctx = createContext(null),
  usePage = () => useContext(ctx)
const txt = (i, t) => i.name?.trim() || i.source || t('new')
const listOf = (d) => d.groups.flatMap((g) => g.items).filter((i) => !i.hidden)
function readable(c) {
  const [r, g, b] = c
    .slice(1)
    .match(/../g)
    .map((v) => parseInt(v, 16) / 255)
    .map((x) => (x > 0.04045 ? ((x + 0.055) / 1.055) ** 2.4 : x / 12.92))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.19 ? '#090B15' : '#fff'
}

function Brand({ d }) {
  return d.logo ? (
    <img className="mark" alt="" src={d.logo} />
  ) : (
    <i
      className="mark monogram"
      style={{ background: d.accent || '#83d7f8', color: readable(d.accent || '#83d7f8') }}
    >
      {Array.from(d.name || 'S')[0].toUpperCase()}
    </i>
  )
}
function Isolated({ mode, children }) {
  const host = useRef(),
    [root, setRoot] = useState(null)
  useLayoutEffect(() => {
    const h = host.current
    setRoot(h.shadowRoot || h.attachShadow({ mode: 'open' }))
    const measure = () => h.style.setProperty('--bar', Math.round(h.getBoundingClientRect().top) + 'px')
    measure()
    const observer = new ResizeObserver(measure)
    const nav = document.querySelector('header.kn')
    if (nav) observer.observe(nav)
    window.addEventListener('resize', measure)
    return () => {
      observer.disconnect()
      window.removeEventListener('resize', measure)
    }
  }, [])
  return (
    <div ref={host} className="sd-designer" data-theme={mode}>
      {root &&
        createPortal(
          <>
            <style>{designerCSS}</style>
            {children}
          </>,
          root,
        )}
    </div>
  )
}
function Btn({ label, icon: Icon, children, className = '', ...props }) {
  return (
    <button
      type="button"
      className={className + (children ? '' : ' icon')}
      aria-label={label}
      title={label}
      {...props}
    >
      {Icon && <Icon />}
      {children}
    </button>
  )
}
function Seg({ options, value, set, label, compact = false, className = '' }) {
  const { t } = usePage()
  return (
    <div className={'seg ' + className} role="group" aria-label={label}>
      {options.map(([v, I]) => (
        <Btn
          key={v}
          label={compact ? t(v) : undefined}
          icon={I}
          aria-pressed={value === v}
          data-tab={v}
          onClick={() => set(v)}
        >
          {compact ? null : <span>{t(v)}</span>}
        </Btn>
      ))}
    </div>
  )
}
function Pop({ trigger, label, className = '', children }) {
  const [open, toggle] = useState(false),
    el = useRef(),
    button = useRef()
  useEffect(() => {
    if (!open) return
    const outside = (e) => {
      if (!e.composedPath().includes(el.current)) toggle(false)
    }
    const keys = (e) => {
      if (e.key === 'Escape') {
        e.stopPropagation()
        toggle(false)
        button.current.focus()
      }
    }
    document.addEventListener('pointerdown', outside)
    document.addEventListener('focusin', outside)
    document.addEventListener('keydown', keys, true)
    return () => {
      document.removeEventListener('pointerdown', outside)
      document.removeEventListener('focusin', outside)
      document.removeEventListener('keydown', keys, true)
    }
  }, [open])
  return (
    <div className={'pop ' + className} ref={el}>
      <button
        ref={button}
        type="button"
        title={label}
        aria-label={label}
        aria-expanded={open}
        onClick={() => toggle(!open)}
      >
        {trigger}
      </button>
      {open && (
        <div
          className="dropdown"
          onClick={(e) => {
            if (e.target.closest('button')) toggle(false)
          }}
        >
          {children}
        </div>
      )}
    </div>
  )
}
function Lang() {
  const { lang, changeLang, t } = usePage()
  return (
    <Pop
      label={t('locale')}
      className="lang"
      trigger={
        <>
          <Globe2 />
          {lang.toUpperCase()}
          <ChevronDown />
        </>
      }
    >
      {Object.entries(languages).map(([k, v]) => (
        <button key={k} lang={k} onClick={() => changeLang(k)}>
          {v}
          {lang === k && <Check />}
        </button>
      ))}
    </Pop>
  )
}
function Toggle({ label, v, flip }) {
  return (
    <button type="button" className="toggle" role="switch" aria-checked={v} onClick={() => flip(!v)}>
      <span>{label}</span>
      <i />
    </button>
  )
}
function Identity() {
  const { d, set, t, notify, errors } = usePage()
  const [hex, hexSet] = useState(d.accent),
    file = useRef()
  useEffect(() => hexSet(d.accent), [d.accent])
  function upload(e) {
    const f = e.target.files?.[0]
    e.target.value = ''
    if (!f) return
    const bad = () => notify(t('invalidImage'))
    if (!/^image\/(png|jpeg|webp)$/.test(f.type) || f.size > 2 * 1024 * 1024) return bad()
    const fr = new FileReader()
    fr.onerror = bad
    fr.onload = () => {
      const img = new Image()
      img.onerror = bad
      img.onload = () => {
        if (!img.width || img.width * img.height > 32000000) return bad()
        const cv = document.createElement('canvas'),
          s = 240 / Math.max(img.width, img.height)
        cv.width = cv.height = 240
        cv.getContext('2d').drawImage(
          img,
          (240 - img.width * s) / 2,
          (240 - img.height * s) / 2,
          img.width * s,
          img.height * s,
        )
        set({ logo: cv.toDataURL() })
      }
      img.src = fr.result
    }
    fr.readAsDataURL(f)
  }
  return (
    <div className="fields">
      <div className="field">
        <label>{t('logo')}</label>
        <div className="logoEditor">
          <Brand d={d} />
          <div>
            <Btn className="outline small" icon={Upload} onClick={() => file.current.click()}>
              {t('upload')}
            </Btn>
            <small>PNG, JPG, WebP · 2 MB</small>
          </div>
          {d.logo && <Btn label={t('original')} icon={RotateCcw} onClick={() => set({ logo: '' })} />}
          <input ref={file} type="file" accept="image/png,image/jpeg,image/webp" hidden onChange={upload} />
        </div>
      </div>
      <div className="field">
        <label htmlFor="pageName">{t('name')}</label>
        <input
          id="pageName"
          value={d.name}
          maxLength={64}
          onChange={(e) => set({ name: e.target.value })}
          aria-invalid={!!errors.name}
        />
        {errors.name && <small className="error">{t('badName')}</small>}
      </div>
      <div className="field">
        <label htmlFor="hex">{t('accent')}</label>
        <div className="swatches">
          {colors.map((c) => (
            <Btn
              key={c}
              label={c}
              style={{ '--sw': c, color: readable(c) }}
              aria-pressed={d.accent === c}
              onClick={() => set({ accent: c })}
            >
              {d.accent === c ? <Check /> : null}
            </Btn>
          ))}
        </div>
        <div className="hex">
          <input
            type="color"
            value={d.accent}
            aria-label={t('custom')}
            onChange={(e) => set({ accent: e.target.value.toUpperCase() })}
          />
          <input
            id="hex"
            value={hex}
            spellCheck="false"
            maxLength="7"
            onChange={(e) => {
              const s = e.target.value.toUpperCase()
              hexSet(s)
              if (/^#?[A-F0-9]{6}$/.test(s)) set({ accent: '#' + s.slice(-6) })
            }}
            onBlur={() => hexSet(d.accent)}
            onKeyDown={(e) => e.key === 'Enter' && e.target.blur()}
          />
          <Palette />
        </div>
      </div>
      <div className="field">
        <Toggle label={t('cover')} v={d.banner} flip={(banner) => set({ banner })} />
        {d.banner && (
          <div className="covers">
            {covers.map((v) => (
              <button
                key={v}
                aria-label={t(v)}
                aria-pressed={d.cover === v}
                onClick={() => set({ cover: v })}
              >
                <span style={{ backgroundImage: artwork(v) }}>
                  {d.cover === v && (
                    <i>
                      <Check />
                    </i>
                  )}
                </span>
                {t(v)}
              </button>
            ))}
          </div>
        )}
      </div>
      <div className="field">
        <label>{t('theme')}</label>
        <Seg
          label={t('theme')}
          options={[
            ['light', Sun],
            ['dark', Moon],
            ['auto', Monitor],
          ]}
          value={d.theme}
          set={(theme) => set({ theme })}
        />
      </div>
    </div>
  )
}
function Period({ value, set }) {
  const { t } = usePage()
  return (
    <div className="seg period" role="group" aria-label={t('period')}>
      {range.map((v) => (
        <button key={v} aria-pressed={v === value} onClick={() => set(v)}>
          {v} {t('days')}
        </button>
      ))}
    </div>
  )
}
function Options() {
  const { d, set, t, errors, period, domains, domainOffer, taken } = usePage()
  return (
    <div className="fields">
      <div className="field">
        <label htmlFor="slug">{t('link')}</label>
        <small>{location.host}/s/</small>
        <input
          id="slug"
          maxLength="48"
          autoCapitalize="none"
          placeholder={d.id}
          value={d.slug}
          spellCheck={false}
          onChange={(e) => set({ slug: e.target.value.toLowerCase().replace(/\s+/g, '-') })}
          aria-invalid={!!errors.slug}
        />
        {errors.slug && <small className="error">{t(d.slug === taken ? 'taken' : 'badSlug')}</small>}
      </div>
      {domains && (
        <div className="field">
          <a href={domains} target="_blank" rel="noopener" className="secondary">
            {t(domainOffer ? 'requestDomain' : 'domain')} ↗
          </a>
        </div>
      )}
      <div className="field">
        <label>{t('period')}</label>
        <Period
          value={d.days}
          set={(days) => {
            period(null)
            set({ days })
          }}
        />
      </div>
      {['percent', 'history', 'updates'].map((k) => (
        <Toggle key={k} label={t(k)} v={d[k]} flip={(v) => set({ [k]: v })} />
      ))}
    </div>
  )
}
function Services() {
  const { d, t, set } = usePage()
  const [edit, change] = useState(null),
    [over, hover] = useState(null),
    drag = useRef()
  const update = (fn) => {
    const v = structuredClone(d.groups)
    fn(v)
    set({ groups: v })
  }
  function move(gi, i, to, before) {
    if (to < 0 || to >= d.groups.length) return
    update((v) => {
      const [s] = v[gi].items.splice(i, 1)
      v[to].items.splice(before ?? v[to].items.length, 0, s)
    })
  }
  function drop(to, target) {
    hover(null)
    if (!drag.current) return
    const { gi, i } = drag.current
    drag.current = null
    move(gi, i, to, gi === to && target > i ? target - 1 : target)
  }
  function rename(el, gi, i) {
    return (
      <input
        key={el.key}
        aria-label={t('rename')}
        autoFocus
        value={el.name}
        placeholder={el.source || t('new')}
        onFocus={(e) => e.target.select()}
        onBlur={() => change(null)}
        maxLength={48}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === 'Escape') change(null)
        }}
        onChange={(e) =>
          update((g) => {
            const item = i === undefined ? g[gi] : g[gi].items[i]
            item.name = e.target.value
          })
        }
      />
    )
  }
  return (
    <div className="groupEdit">
      <h2>{t('groups')}</h2>
      <p>{t('groupHint')}</p>
      {d.groups.map((group, gi) => {
        const name = txt(group, t)
        const swap = (n) => update((g) => g.splice(n, 0, g.splice(gi, 1)[0]))
        return (
          <div key={group.key} className="editGroup">
            <div className="editGroupTitle">
              {edit === group.key ? (
                rename(group, gi)
              ) : (
                <button onClick={() => change(group.key)} title={t('rename')}>
                  {name}
                  <Pencil />
                </button>
              )}
              <Btn
                label={t('up') + ' · ' + name}
                icon={ArrowUp}
                disabled={gi === 0}
                onClick={() => swap(gi - 1)}
              />
              <Btn
                label={t('down') + ' · ' + name}
                icon={ArrowDown}
                disabled={gi === d.groups.length - 1}
                onClick={() => swap(gi + 1)}
              />
              {!group.items.length && (
                <Btn label={t('remove')} icon={Trash2} onClick={() => update((g) => g.splice(gi, 1))} />
              )}
            </div>
            <div
              onDragOver={(e) => {
                e.preventDefault()
                hover(group.key)
              }}
              onDrop={(e) => {
                e.preventDefault()
                drop(gi, group.items.length)
              }}
              className={over === group.key ? 'target' : ''}
            >
              {group.items.map((item, i) => {
                const label = txt(item, t)
                return (
                  <div
                    key={item.key}
                    className={
                      'editItem ' + (item.hidden ? 'muted ' : '') + (over === item.key ? 'target' : '')
                    }
                    draggable={edit !== item.key}
                    onDragStart={(e) => {
                      drag.current = { gi, i }
                      e.dataTransfer.setData('text/plain', item.key)
                    }}
                    onDragEnd={() => {
                      hover(null)
                      drag.current = null
                    }}
                    onDragOver={(e) => {
                      e.stopPropagation()
                      e.preventDefault()
                      hover(item.key)
                    }}
                    onDrop={(e) => {
                      e.preventDefault()
                      e.stopPropagation()
                      drop(
                        gi,
                        i +
                          (e.clientY >
                          e.currentTarget.getBoundingClientRect().top + e.currentTarget.offsetHeight / 2
                            ? 1
                            : 0),
                      )
                    }}
                  >
                    <GripVertical />
                    {edit === item.key ? (
                      rename(item, gi, i)
                    ) : (
                      <button title={t('rename')} className="itemLabel" onClick={() => change(item.key)}>
                        {label}
                      </button>
                    )}
                    <Btn
                      label={t(item.hidden ? 'show' : 'hide') + ' · ' + label}
                      icon={item.hidden ? EyeOff : Eye}
                      onClick={() =>
                        update((g) => {
                          g[gi].items[i].hidden = !item.hidden
                        })
                      }
                    />
                    <Pop
                      className={gi === d.groups.length - 1 && i > 0 ? 'upward' : ''}
                      label={t('more') + ' · ' + label}
                      trigger={<MoreHorizontal />}
                    >
                      <button onClick={() => change(item.key)}>
                        <Pencil />
                        {t('rename')}
                      </button>
                      <button disabled={!i} onClick={() => move(gi, i, gi, i - 1)}>
                        <ArrowUp />
                        {t('up')}
                      </button>
                      <button
                        disabled={i === group.items.length - 1}
                        onClick={() => move(gi, i, gi, i + 1)}
                      >
                        <ArrowDown />
                        {t('down')}
                      </button>
                      {d.groups.length > 1 && <small>{t('move')}</small>}
                      {d.groups.map(
                        (v, j) =>
                          j !== gi && (
                            <button key={v.key} onClick={() => move(gi, i, j)}>
                              <ArrowRight />
                              {txt(v, t)}
                            </button>
                          ),
                      )}
                    </Pop>
                  </div>
                )
              })}
              {!group.items.length && <span className="emptyDrop">{t('empty')}</span>}
            </div>
          </div>
        )
      })}
      <Btn
        className="outline add"
        disabled={d.groups.length >= 6}
        icon={Plus}
        onClick={() => {
          const key = 'new' + Date.now()
          update((g) => g.push({ key, name: t('new'), items: [] }))
          change(key)
        }}
      >
        {t('add')}
      </Btn>
    </div>
  )
}
function Sidebar() {
  const { d, switchTo, t, tab, setTab, companies, reset } = usePage()
  return (
    <aside>
      <Pop
        className="companies"
        label={t('spaces') + ' · ' + companies.find((v) => v.id === d.id).name}
        trigger={
          <>
            <Brand d={d} />
            <span>
              <b>{companies.find((v) => v.id === d.id).name}</b>
              <small>{t('publicPage')}</small>
            </span>
            <ChevronsUpDown />
          </>
        }
      >
        <small>{t('spaces')}</small>
        {companies.map((co) => (
          <button key={co.id} onClick={() => switchTo(co.id)}>
            <Brand d={co.id === d.id ? d : co} />
            <span>
              <b>{co.name}</b>
              <small>{co.personal ? t('personal') : t('team')}</small>
            </span>
            {co.id === d.id && <Check />}
          </button>
        ))}
      </Pop>
      <Seg
        className="tabs"
        label={t('edit')}
        options={[
          ['brand', Palette],
          ['services', Layers],
          ['options', SlidersHorizontal],
        ]}
        value={tab}
        set={setTab}
      />
      <div className="scrollFields" key={d.id + tab}>
        {tab === 'brand' ? <Identity /> : tab === 'services' ? <Services /> : <Options />}
        <Btn className="restore" icon={RotateCcw} onClick={reset}>
          {t('reset')}
        </Btn>
      </div>
    </aside>
  )
}
function Signature() {
  const { t } = usePage()
  return (
    <footer>
      {t('built')}{' '}
      <b>
        <Activity />
        StatusDrop
      </b>
      <span>·</span> KaiCorp Labs
    </footer>
  )
}

// Both the editor and the reader render the same projection. The editor receives
// ninety daily buckets and slices them locally when the preview period changes.
function layout(b, t) {
  const design = b.design || {
    slug: '',
    accent: colors[0],
    cover: 'mountains',
    theme: 'auto',
    banner: true,
    days: 30,
    percent: true,
    history: true,
    updates: true,
  }
  const monitors = new Map(b.monitors.map((m) => [m.id, m]))
  const item = (id, name = '') => {
    const source = monitors.get(id).name
    monitors.delete(id)
    return { key: id, name, source, hidden: !!b.settings && !b.settings.public.includes(id) }
  }
  const groups = (design.groups || []).map((g, i) => ({
    key: 'group' + i,
    name: g.name,
    items: (g.items || []).filter((v) => monitors.has(v.id)).map((v) => item(v.id, v.name)),
  }))
  if (!groups.length) groups.push({ key: 'default', name: t('services'), items: [] })
  for (const [id] of monitors) groups[0].items.push(item(id))
  return { ...design, logo: design.logo || '', id: b.id, name: b.settings?.publicTitle || b.name, groups }
}
function payload(d, revision) {
  const { slug, accent, cover, theme, banner, days, percent, history, updates, logo } = d
  const groups = d.groups.map((g) => ({
    name: g.name.trim(),
    items: g.items.map((i) => ({ id: i.key, name: i.name.trim() })),
  }))
  return {
    revision,
    name: d.name.trim(),
    selected: listOf(d).map((v) => v.key),
    design: { slug, accent, cover, theme, banner, days, percent, history, updates, logo, groups },
  }
}
const health = (m) =>
  !m.active ? 'paused' : m.issues.some((i) => !i.closed) ? 'incident' : !m.last ? 'noData' : 'healthy'
const timestamp = (at, l, clock = true) =>
  !at
    ? '—'
    : new Date(at * 1000).toLocaleString(l, {
        day: 'numeric',
        month: 'short',
        timeZone: 'UTC',
        ...(clock ? { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' } : {}),
      }) + (clock ? ' UTC' : '')
function ServiceRow({ item, days }) {
  const { d, lang, t, b } = usePage()
  const [expanded, expand] = useState(false),
    [day, pick] = useState(null)
  const m = item.monitor,
    points = m.points.slice(-days),
    name = txt(item, t)
  const status = health(m)
  const I = /api/i.test(name)
    ? Braces
    : /login|auth|access|acceso/i.test(name)
      ? KeyRound
      : /media|video/i.test(name)
        ? Video
        : /cloud|cdn/i.test(name)
          ? Cloud
          : /card|payment/i.test(name)
            ? CreditCard
            : /storage/i.test(name)
              ? HardDrive
              : /web/i.test(name)
                ? Globe2
                : Server
  const fmt = ({ up, down }) =>
    up + down
      ? (up / (up + down)).toLocaleString(lang, {
          style: 'percent',
          minimumFractionDigits: 2,
          maximumFractionDigits: 2,
        })
      : '—'
  const total = points.reduce((sum, p) => ({ up: sum.up + p.up, down: sum.down + p.down }), {
    up: 0,
    down: 0,
  })
  const date = (i) => timestamp(b.start + (m.points.length - points.length + i) * b.step, lang, false)
  return (
    <div className={'service ' + (status === 'incident' ? 'warn' : status === 'healthy' ? '' : 'quiet')}>
      <button className="serviceBtn" aria-expanded={expanded} onClick={() => expand(!expanded)}>
        <span className="rowName">
          <i>
            <I />
          </i>
          <span>
            <b>{name}</b>
            <small>
              <em />
              {t(status)}
            </small>
          </span>
        </span>
        <span className="bars" aria-hidden="true" data-length={days} onMouseLeave={() => pick(null)}>
          {points.map((v, i) => (
            <i
              key={i}
              onMouseEnter={() => pick(i)}
              className={v.down ? (v.up ? 'gap' : 'out') : v.up ? '' : 'unknown'}
            />
          ))}
          {day !== null && points[day] && (
            <span
              className="tip"
              style={{ left: Math.min(80, Math.max(20, ((day + 0.5) * 100) / days)) + '%' }}
            >
              {date(day)} · {fmt(points[day])}
            </span>
          )}
        </span>
        {d.percent && <strong className="rate">{fmt(total)}</strong>}
        <ChevronDown className="carat" />
      </button>
      {expanded && (
        <div className="moreStats">
          <span>
            {date(0)} – {t('today')}
          </span>
          <span>
            {t('checks')} · {total.up + total.down}
          </span>
          <span>
            {t('failed')} · {total.down}
          </span>
          <b>
            {t('latency')} · {m.p95 >= 0 ? m.p95 + ' ms' : '—'}
          </b>
        </div>
      )}
    </div>
  )
}
function Event({ issue }) {
  const { lang, t } = usePage(),
    m = issue.item.monitor
  const title = issue.title === m.name + ' is failing' ? t('autoIssue') : issue.title
  const notes = [
    ...(issue.closed ? [{ ts: issue.closed, message: t('resolved') }] : []),
    ...[...(issue.updates || [])].reverse(),
    { ts: issue.opened, message: t('investigate') },
  ]
  return (
    <details className="event" open={!issue.closed}>
      <summary>
        <span>
          <b>
            {title} · {txt(issue.item, t)}
          </b>
          <small>{timestamp(issue.opened, lang)}</small>
        </span>
        <strong className={issue.closed ? 'goodInk' : 'warnInk'}>
          {t(issue.closed ? 'resolved' : 'incident')}
        </strong>
        <ChevronDown />
      </summary>
      <div className="timeline">
        {notes.map((note, i) => (
          <div key={i}>
            <time>{timestamp(note.ts, lang)}</time>
            <span>{note.message}</span>
          </div>
        ))}
      </div>
    </details>
  )
}
function PublicView() {
  const { d, b, lang, t, subscribe, days, period, live } = usePage()
  const byID = new Map(b.monitors.map((m) => [m.id, m]))
  const groups = d.groups
    .map((g) => ({
      ...g,
      items: g.items
        .filter((v) => !v.hidden && byID.has(v.key))
        .map((v) => ({ ...v, monitor: byID.get(v.key) })),
    }))
    .filter((g) => g.items.length)
  const visible = groups.flatMap((g) => g.items)
  const has = visible.length > 0
  const issues = visible
    .flatMap((item) => item.monitor.issues.map((v) => ({ ...v, item })))
    .sort((a, b) => b.opened - a.opened)
  const active = issues.filter((i) => !i.closed),
    past = issues.filter((i) => i.closed && i.closed >= b.start + (b.days - days) * b.step)
  const warn = active.length > 0
  const ok = has && visible.every((v) => health(v.monitor) === 'healthy')
  const Status = warn ? TriangleAlert : ok ? CircleCheck : has ? Clock3 : EyeOff
  const windows = live ? b.windows : b.settings.alerts.slots?.filter((v) => v.announce)
  return (
    <div className={'public ' + (d.percent ? '' : 'noRate')}>
      <div className="publicHeader">
        <div className="wordmark">
          <Brand d={d} />
          <h2>{d.name || '—'}</h2>
        </div>
        {d.updates && b.subscriptions && has && (
          <Btn icon={Bell} className="action" onClick={subscribe}>
            {t('subscribe')}
          </Btn>
        )}
      </div>
      <div
        className={'hero ' + (!ok ? 'warn ' : '') + (d.banner ? 'illustrated' : 'plain')}
        style={d.banner ? { '--art': artwork(d.cover) } : {}}
      >
        <div className="heroInk">
          <span>
            <Status />
          </span>
          <div>
            <h2>
              {t(
                !has
                  ? 'noServices'
                  : warn
                    ? 'partial'
                    : ok
                      ? 'ok'
                      : visible.every((v) => !v.monitor.last)
                        ? 'noChecks'
                        : 'partialPause',
              )}
            </h2>
            <small>
              <Clock3 />
              {t('updated')} · {timestamp(b.now, lang)}
            </small>
          </div>
        </div>
      </div>
      {windows?.map((w, i) => {
        const relevant = visible.filter((v) => w.ids.includes(v.key))
        return (
          relevant.length > 0 && (
            <div key={i} className="notice">
              <CalendarClock />
              <div>
                <b>{t('schedule')}</b>
                <small>
                  {relevant.map((i) => txt(i, t)).join(' · ')} ·{' '}
                  {timestamp(Date.parse(w.start + ':00Z') / 1000, lang)} · {w.mins} min
                </small>
              </div>
            </div>
          )
        )
      })}
      {active.map((i) => (
        <Event key={i.item.key + i.opened} issue={i} />
      ))}
      {has && (
        <>
          <div className="serviceHead">
            <h3>{t('services')}</h3>
            <Period value={days} set={period} />
          </div>
          {groups.map((g) => (
            <section className="serviceGroup" key={g.key}>
              <h4>{txt(g, t)}</h4>
              {g.items.map((item) => (
                <ServiceRow key={item.key} item={item} days={days} />
              ))}
            </section>
          ))}
          {d.history && (
            <section className="past">
              <h3>{t('past')}</h3>
              {past.length ? (
                past.map((i) => <Event key={i.item.key + i.opened} issue={i} />)
              ) : (
                <p>{t('noEvents')}</p>
              )}
            </section>
          )}
        </>
      )}
      <Signature />
    </div>
  )
}
function EmailView() {
  const { kind, setKind, lang, d, t, revision, api } = usePage()
  const [state, update] = useState({})
  useEffect(() => {
    const ctrl = new AbortController()
    const timer = setTimeout(async () => {
      try {
        const mail = await api(
          '/api/spaces/' + d.id + '/design-preview',
          {
            ...payload(d, revision),
            lang,
            id: { incident: 'down', confirm: 'confirm', recovery: 'up' }[kind],
          },
          ctrl.signal,
        )
        if (!ctrl.signal.aborted) update({ mail })
      } catch (e) {
        if (!ctrl.signal.aborted) update({ error: e.message })
      }
    }, 300)
    return () => {
      clearTimeout(timer)
      ctrl.abort()
    }
  }, [d, kind, lang, revision])
  return (
    <div className="emailPreview">
      <div className="template">
        <label htmlFor="kind">{t('mailType')}</label>
        <select id="kind" value={kind} onChange={(e) => setKind(e.target.value)}>
          {['incident', 'recovery', 'confirm'].map((v) => (
            <option key={v} value={v}>
              {t(v)}
            </option>
          ))}
        </select>
      </div>
      {state.mail ? (
        <div className="mailFrame">
          <b>{state.mail.subject}</b>
          <iframe
            title={t('preview')}
            sandbox="allow-same-origin"
            referrerPolicy="no-referrer"
            srcDoc={state.mail.body}
            onLoad={(e) => {
              const frame = e.currentTarget,
                doc = frame.contentDocument
              if (!doc) return
              for (const a of doc.links) a.removeAttribute('href')
              frame.style.height = doc.body.offsetHeight + 12 + 'px'
            }}
          />
        </div>
      ) : (
        <p role="status">
          {state.error
            ? t(
                state.error === 'conflict'
                  ? 'conflictAsk'
                  : state.error === 'slug'
                    ? 'badSlug'
                    : state.error === 'invalid'
                      ? 'invalidData'
                      : 'failure',
              )
            : '…'}
        </p>
      )}
      <p>
        <Mail />
        {t('mailNote')}
      </p>
    </div>
  )
}
function Sheet({ close, children, label }) {
  const el = useRef(),
    { t, modal } = usePage()
  useEffect(() => {
    const node = el.current
    node.showModal()
    return () => node.close()
  }, [])
  return (
    <dialog
      aria-label={label || t(modal)}
      ref={el}
      onCancel={(e) => {
        e.preventDefault()
        close()
      }}
      onClick={(e) => {
        if (e.target === el.current) close()
      }}
    >
      <div className="sheet">
        <Btn className="x" label={t('close')} icon={X} onClick={close} />
        {children}
      </div>
    </dialog>
  )
}
function Stage() {
  const {
    t,
    d,
    view,
    setView,
    device,
    setDevice,
    readerTheme,
    focus,
    toggleFocus,
    live,
    editLink,
    copy,
    openLocal,
  } = usePage()
  const scroller = useRef()
  useLayoutEffect(() => {
    scroller.current?.scrollTo(0, 0)
  }, [d.id, view, device, focus])
  const link = document.querySelector('#app')?.dataset.domainSpace
    ? location.host
    : location.host + '/s/' + (d.slug || d.id)
  return (
    <main className={'stage ' + (device === 'phone' && !live ? 'phone ' : '') + (live ? 'live' : '')}>
      {!live && (
        <div className="toolbar">
          <Seg
            label={t('preview')}
            options={[
              ['page', PanelTop],
              ['email', Mail],
            ]}
            value={view}
            set={setView}
          />
          <Seg
            className="device"
            label={t('preview')}
            options={[
              ['desktop', Monitor],
              ['phone', Smartphone],
            ]}
            value={device}
            set={setDevice}
            compact
          />
          <Btn
            className="expand"
            icon={focus ? Minimize2 : Maximize2}
            onClick={toggleFocus}
            aria-label={t(focus ? 'back' : 'expand')}
          >
            <span>{t(focus ? 'back' : 'expand')}</span>
          </Btn>
        </div>
      )}
      <div className="frame">
        {!live && view === 'page' && (
          <div className="address">
            <div className="traffic">
              <i />
              <i />
              <i />
            </div>
            <Btn onClick={editLink} title={t('link')} className="url">
              <LockKeyhole />
              <span>{link}</span>
              <Pencil />
            </Btn>
            <div className="editorLinks">
              <Btn label={t('copy')} icon={Copy} onClick={copy} />
              <Btn label={t('open')} icon={ExternalLink} onClick={openLocal} />
            </div>
          </div>
        )}
        <div
          className="canvas"
          ref={scroller}
          key={d.id}
          data-skin={live ? readerTheme : d.theme}
          style={{ '--accent': d.accent, '--contrast': readable(d.accent) }}
        >
          {view === 'page' || live ? <PublicView /> : <EmailView />}
        </div>
      </div>
    </main>
  )
}

const strings = (lang, base) => {
  const tr = translator(lang)
  return (k) => (tr(k) === k ? base[k] || k : tr(k))
}
const pathFor = (d) => (document.querySelector('#app')?.dataset.domainSpace ? '' : '/s/' + (d.slug || d.id))
function Top() {
  const {
    t,
    lang,
    live,
    d,
    undo,
    redo,
    p,
    save,
    dirty,
    busy,
    leave,
    focus,
    toggleFocus,
    changeMode,
    copy,
    readerTheme,
  } = usePage()
  return (
    <header>
      {live ? (
        <>
          <Lang />
          <Btn label={t('theme')} icon={readerTheme === 'dark' ? Sun : Moon} onClick={changeMode} />
          <div className="right">
            <Btn
              icon={Rss}
              label="RSS"
              onClick={() => window.open(pathFor(d) + '/feed.xml', '_blank', 'noopener')}
            />
            <Btn icon={Copy} label={t('copy')} onClick={copy} />
          </div>
        </>
      ) : (
        <>
          <Btn icon={ArrowLeft} onClick={focus ? toggleFocus : leave}>
            {t(focus ? 'back' : 'pages')}
          </Btn>
          <span className="crumb">{t('edit')}</span>
          <div className="right">
            <div className="changes">
              <Btn label={t('undo')} icon={Undo2} disabled={!p.past.length || busy} onClick={undo} />
              <Btn label={t('redo')} icon={Redo2} disabled={!p.next.length || busy} onClick={redo} />
            </div>
            <Btn
              className={'save primary ' + (dirty ? 'dirty' : '')}
              icon={busy ? LoaderCircle : Check}
              onClick={() => save(false)}
              disabled={busy}
              title={dirty ? t('draft') : t('save')}
              aria-label={t('save')}
            >
              <span>{t('save')}</span>
            </Btn>
          </div>
        </>
      )}
    </header>
  )
}
function Main({ data, children, mode }) {
  const { live, focus, mobile, see, t, msg, copyText } = data
  return (
    <Isolated mode={mode}>
      <ctx.Provider value={data}>
        <div
          className={
            'app ' + (focus || live ? 'wide ' : '') + (mobile ? 'previewing ' : '') + (live ? 'isLive' : '')
          }
        >
          <Top />
          {!live && !focus && (
            <nav className="mobileTabs">
              <Seg
                label={t('pages')}
                options={[
                  ['edit', Paintbrush],
                  ['preview', Eye],
                ]}
                value={mobile ? 'preview' : 'edit'}
                set={(v) => see(v === 'preview')}
              />
              <Btn
                icon={Undo2}
                label={t('undo')}
                disabled={!data.p.past.length || data.busy}
                onClick={data.undo}
              />
              <Btn
                icon={Redo2}
                label={t('redo')}
                disabled={!data.p.next.length || data.busy}
                onClick={data.redo}
              />
            </nav>
          )}
          <div className="layout">
            {!live && !focus && <Sidebar />}
            <Stage />
          </div>
          {children}
          {copyText && (
            <Sheet close={data.clearCopy} label={t('copy')}>
              <div className="request">
                <h2>{t('copy')}</h2>
                <input
                  aria-label={t('link')}
                  autoFocus
                  readOnly
                  onFocus={(e) => e.target.select()}
                  value={copyText}
                />
              </div>
            </Sheet>
          )}
          <div role="status" className={msg ? 'toast' : ''}>
            {msg && (
              <>
                <Activity />
                {msg}
              </>
            )}
          </div>
        </div>
      </ctx.Provider>
    </Isolated>
  )
}
function useFeedback(t) {
  const [msg, say] = useState(''),
    [copyText, offer] = useState('')
  const timer = useRef()
  useEffect(() => () => clearTimeout(timer.current), [])
  function notify(m) {
    clearTimeout(timer.current)
    say(m)
    timer.current = setTimeout(() => say(''), 4100)
  }
  async function copyURL(d) {
    const url = location.origin + pathFor(d)
    try {
      await navigator.clipboard.writeText(url)
      notify(t('copied'))
    } catch {
      offer(url)
    }
  }
  return { notify, msg, copyURL, copyText, clearCopy: () => offer('') }
}
export function PublicPage({ b, lang, base, range }) {
  const t = strings(lang, base),
    d = layout(b, t)
  const feedback = useFeedback(t)
  const [choice, choose] = useState(null)
  const readerTheme = choice || d.theme
  const data = {
    ...feedback,
    t,
    lang,
    d,
    b,
    live: true,
    readerTheme,
    days: b.days,
    period: range,
    changeMode: () =>
      choose(
        readerTheme === 'dark' ||
          (readerTheme === 'auto' && matchMedia('(prefers-color-scheme:dark)').matches)
          ? 'light'
          : 'dark',
      ),
    changeLang: (v) => {
      const u = new URL(location.href)
      u.searchParams.set('lang', v)
      location.assign(u)
    },
    subscribe: () => {
      location.hash = '/subscribe'
    },
    copy: () => feedback.copyURL(d),
  }
  return (
    <Main
      data={data}
      mode={
        readerTheme === 'auto'
          ? matchMedia('(prefers-color-scheme:dark)').matches
            ? 'dark'
            : 'light'
          : readerTheme
      }
    />
  )
}
export function PageEditor({ b, base, lang, api, spaces, changeSpace, refresh, theme }) {
  const t = strings(lang, base)
  const [p, put] = useState(() => {
    const v = layout(b, t)
    return { v, saved: v, past: [], next: [], revision: b.settings.revision }
  })
  const d = p.v,
    dirty = JSON.stringify(d) !== JSON.stringify(p.saved)
  const feedback = useFeedback(t),
    { notify } = feedback
  const [view, setView] = useState('page'),
    [kind, setKind] = useState('incident'),
    [device, setDevice] = useState('desktop')
  const [tab, select] = useState('brand'),
    [focus, fullscreen] = useState(false),
    [mobile, see] = useState(false)
  const [modal, setModal] = useState(''),
    [custom, period] = useState(null),
    [busy, lock] = useState(false)
  const [taken, deny] = useState('')
  const pending = useRef(null),
    inFlight = useRef(false)
  const errors = {
    slug:
      !!d.slug &&
      (d.slug === taken ||
        d.slug.length < 3 ||
        d.slug.length > 48 ||
        !/^[a-z0-9]+(-[a-z0-9]+)*$/.test(d.slug) ||
        /^(?:[a-f0-9]{32}|[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12})$/.test(d.slug)),
    name: !d.name.trim(),
  }
  function set(change) {
    if (inFlight.current) return
    if (Object.hasOwn(change, 'slug')) deny('')
    put((o) => {
      const v = { ...o.v, ...change }
      if (JSON.stringify(o.v) === JSON.stringify(v)) return o
      return { ...o, v, past: [...o.past.slice(-24), o.v], next: [] }
    })
  }
  function undo() {
    if (p.past.length && !busy) {
      period(null)
      put({ ...p, v: p.past.at(-1), past: p.past.slice(0, -1), next: [p.v, ...p.next] })
    }
  }
  function redo() {
    if (p.next.length && !busy) {
      period(null)
      put({ ...p, v: p.next[0], next: p.next.slice(1), past: [...p.past, p.v] })
    }
  }
  function goTab(k) {
    select(k)
    see(false)
    fullscreen(false)
  }
  function next(action) {
    if (busy) return
    if (!dirty) return action()
    pending.current = action
    setModal('discard')
  }
  function close() {
    setModal('')
    pending.current = null
  }
  const diff = listOf(d).filter((v) => !listOf(p.saved).some((i) => i.key === v.key))
  const hidden = listOf(p.saved).filter((v) => !listOf(d).some((i) => i.key === v.key))
  async function save(confirm) {
    if (inFlight.current) return
    if (errors.name || errors.slug) {
      goTab(errors.name ? 'brand' : 'options')
      notify(t(errors.name ? 'badName' : 'badSlug'))
      return
    }
    if (d.groups.some((g) => !g.name.trim())) {
      goTab('services')
      notify(t('groupRequired'))
      return
    }
    if (!confirm && (diff.length || hidden.length)) {
      setModal('publish')
      return
    }
    close()
    inFlight.current = true
    lock(true)
    try {
      const v = payload(d, p.revision)
      await api('/api/spaces/' + b.id + '/design', { ...v, confirm })
      liveDesignRef.current = true
      put((o) => ({ ...o, saved: d, revision: p.revision + 1 }))
      refresh()
      notify(t('saved'))
    } catch (e) {
      if (e.message === 'slug') {
        deny(d.slug)
        goTab('options')
        notify(t('taken'))
      } else if (e.message === 'conflict') {
        setModal('conflict')
      } else notify(t(e.message === 'invalid' ? 'invalidData' : 'failure'))
    } finally {
      inFlight.current = false
      lock(false)
    }
  }
  function visit(action) {
    if (dirty || (!b.design && !liveDesignRef.current)) return notify(t('saveOpen'))
    if (!listOf(d).length) return notify(t('noServices'))
    action()
  }
  const liveDesignRef = useRef(false)
  useEffect(() => {
    if (b.design) liveDesignRef.current = true
  }, [b.design])
  useEffect(() => {
    const unload = (e) => {
      if (dirty) {
        e.preventDefault()
        e.returnValue = ''
      }
    }
    const key = (e) => {
      if (modal || feedback.copyText) return
      if (e.key === 'Escape') fullscreen(false)
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        save(false)
      }
      if (
        (e.metaKey || e.ctrlKey) &&
        e.key.toLowerCase() === 'z' &&
        e.composedPath()[0].nodeName !== 'INPUT'
      ) {
        e.preventDefault()
        ;(e.shiftKey ? redo : undo)()
      }
    }
    window.addEventListener('beforeunload', unload)
    document.addEventListener('keydown', key)
    return () => {
      window.removeEventListener('beforeunload', unload)
      document.removeEventListener('keydown', key)
    }
  })
  const data = {
    ...feedback,
    d,
    b,
    p,
    t,
    lang,
    errors,
    revision: p.revision,
    taken,
    api,
    dirty,
    busy,
    save,
    view,
    setView,
    kind,
    setKind,
    tab,
    setTab: goTab,
    set,
    undo,
    redo,
    device,
    setDevice,
    focus,
    toggleFocus: () => fullscreen(!focus),
    mobile,
    see,
    domainOffer: !!b.settings.domainContact,
    domains: b.settings.domainHost || b.settings.domainContact
      ? '/app?view=domain&space=' + b.id + '&lang=' + lang + '&kc_theme=' + theme
      : '',
    modal,
    companies: spaces,
    days: custom || d.days,
    period,
    live: false,
    reset: () => setModal('reset'),
    subscribe: () =>
      visit(() => window.open(pathFor(d) + '?lang=' + lang + '#/subscribe', '_blank', 'noopener')),
    openLocal: () => visit(() => window.open(pathFor(d) + '?lang=' + lang, '_blank', 'noopener')),
    copy: () => visit(() => feedback.copyURL(d)),
    editLink: () => goTab('options'),
    leave: () =>
      next(() => {
        location.hash = '/paginas'
      }),
    switchTo: (id) => {
      if (id !== d.id) next(() => changeSpace(id))
    },
  }
  return (
    <Main data={data} mode={theme}>
      {modal && (
        <Sheet close={close}>
          <div className="request">
            <h2>{t(modal)}</h2>
            <p>{t(modal + 'Ask')}</p>
            {modal === 'publish' && (
              <>
                {diff.length > 0 && (
                  <p>
                    <b>{t('show')}</b> · {diff.map((i) => txt(i, t)).join(', ')}
                  </p>
                )}
                {hidden.length > 0 && (
                  <p>
                    <b>{t('hide')}</b> · {hidden.map((i) => txt(i, t)).join(', ')}
                  </p>
                )}
              </>
            )}
            <div className="confirmBtns">
              <Btn className="outline" onClick={close}>
                {t('cancel')}
              </Btn>
              <Btn
                className="primary"
                onClick={() => {
                  if (modal === 'publish') return save(true)
                  if (modal === 'conflict') return location.reload()
                  if (modal === 'discard') pending.current?.()
                  if (modal === 'reset') {
                    put({ ...p, v: p.saved, past: [], next: [] })
                    period(null)
                    deny('')
                  }
                  close()
                }}
              >
                {t(modal === 'publish' ? 'save' : modal)}
              </Btn>
            </div>
          </div>
        </Sheet>
      )}
    </Main>
  )
}
