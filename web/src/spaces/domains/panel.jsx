import { useContext, createContext, useState, useEffect, useLayoutEffect, useRef } from 'react'
import {
  ArrowLeft,
  ArrowRight,
  ArrowUpRight,
  Activity,
  Check,
  Globe,
  Globe2,
  ShieldCheck,
  ShieldAlert,
  Link2,
  Mail,
  Copy,
  Info,
  LoaderCircle,
  LockKeyhole,
  Maximize2,
  X,
  AlertTriangle,
  Unlink,
  CircleCheck,
  CircleDashed,
  RefreshCw,
} from 'lucide-react'
import { suggestedHost, quoteDraft } from './quote.js'
import { translator } from './copy.js'
import { artwork } from '../design/art.js'
import css from './style.css'
const context = createContext(null),
  useDomain = () => useContext(context)
const stepByStage = {
  new: 1,
  txt: 2,
  reverify: 2,
  creating: 2,
  dns: 3,
  validating: 4,
  issuing: 4,
  routing: 4,
  ready: 4,
  removing: 4,
}
function Brand({ d }) {
  return d.logo ? (
    <img className="mark" alt="" src={d.logo} />
  ) : (
    <span className="mark badgeLogo">
      <Activity />
    </span>
  )
}
function IconBtn({ label, children, ...attrs }) {
  return (
    <button type="button" className="icon" title={label} aria-label={label} {...attrs}>
      {children}
    </button>
  )
}
function CopyBtn({ value, label, showLabel = false, validate }) {
  const { t } = useDomain(),
    [copied, setCopied] = useState(false),
    [manual, setManual] = useState(false)
  useEffect(() => {
    if (copied) {
      const id = setTimeout(() => setCopied(false), 1800)
      return () => clearTimeout(id)
    }
  }, [copied])
  const copy = async () => {
    if (validate && !validate()) return
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
    } catch {
      setManual(true)
    }
  }
  return (
    <span className="copy">
      {showLabel ? (
        <button className="secondary" type="button" onClick={copy}>
          {copied ? <Check /> : <Copy />}
          <span role="status">{copied ? t('copied') : label}</span>
        </button>
      ) : (
        <IconBtn label={copied ? t('copied') : t('copy') + ' · ' + label} onClick={copy}>
          {copied ? <Check /> : <Copy />}
        </IconBtn>
      )}
      {!showLabel && copied && <small role="status">{t('copied')}</small>}
      {manual && (
        <Dialog name={t('manual')} close={() => setManual(false)} kind="manual">
          {showLabel ? (
            <textarea
              rows="8"
              autoFocus
              readOnly
              value={value}
              onFocus={(e) => e.target.select()}
              aria-label={label}
            />
          ) : (
            <input autoFocus readOnly value={value} onFocus={(e) => e.target.select()} aria-label={label} />
          )}
        </Dialog>
      )}
    </span>
  )
}
function Dialog({ name, children, kind, close }) {
  const { t } = useDomain()
  const ref = useRef()
  useLayoutEffect(() => {
    const el = ref.current
    el.showModal()
    return () => el.close()
  }, [])
  return (
    <dialog
      className={kind}
      ref={ref}
      aria-label={name}
      onCancel={(e) => {
        e.preventDefault()
        close()
      }}
      onClick={(e) => {
        if (e.target === ref.current) close()
      }}
    >
      <div className="inside">
        <div className="row modalhead">
          <h2>{name}</h2>
          <IconBtn label={t('close')} onClick={close}>
            <X />
          </IconBtn>
        </div>
        {children}
      </div>
    </dialog>
  )
}
function Diagram({ d }) {
  return (
    <div className={'diagram ' + d.id + '-art'} aria-hidden="true">
      <div className="scheme">
        <svg className="circuit" viewBox="0 0 420 130" fill="none">
          {[false, true].map((m) => (
            <g
              key={String(m)}
              transform={m ? 'translate(420 0) scale(-1 1)' : undefined}
              stroke="currentColor"
              strokeWidth="1.3"
            >
              <path
                className="track"
                d="M0 65H198 M46 43H94C109 43 106 25 120 25H142C155 25 156 48 170 48H188 M46 87H94C109 87 106 105 120 105H142C155 105 156 82 170 82H188"
              />
              <path className="flow" d="M55 65H192" />
              <circle cx="137" cy="25" r="3" />
              <circle cx="125" cy="105" r="3" />
              <circle className="traveler" cx="130" cy="65" r="3.5" fill="currentColor" />
            </g>
          ))}
        </svg>
        <div className="satellite">
          <Globe />
        </div>
        <div className="core">
          <ShieldCheck />
        </div>
        <div className="satellite">
          <Brand d={d} />
        </div>
      </div>
    </div>
  )
}
function Address({ host, verified }) {
  return (
    <div className="address">
      {verified ? <LockKeyhole /> : <Globe2 />}
      <span>{host}</span>
    </div>
  )
}
function Stepper({ step, done, error }) {
  const { t } = useDomain()
  return (
    <ol aria-label={t('setup')}>
      {['domain', 'own', 'DNS', 'HTTPS'].map((key, i) => {
        const past = i + 1 < step || done,
          active = !past && i + 1 === step
        return (
          <li
            key={key}
            aria-current={active ? 'step' : undefined}
            className={past ? 'past' : active ? (error ? 'current fail' : 'current') : ''}
          >
            <span>{past ? <Check /> : i + 1}</span>
            {i < 2 ? t(key) : key}
          </li>
        )
      })}
    </ol>
  )
}
function Fields({ txt }) {
  const { t, state } = useDomain()
  const name = txt ? '_statusdrop.' + state.host : state.host,
    value = txt ? state.token : state.target,
    type = txt ? 'TXT' : 'CNAME'
  return (
    <div className="records">
      <div className="row meta">
        <span>
          {t('record')} <b>{type}</b>
        </span>
        <span>
          TTL <b>{t('ttl')}</b>
        </span>
      </div>
      {[
        ['name', name],
        [txt ? 'value' : 'target', value],
      ].map(([key, val]) => (
        <div className="row data" key={key}>
          <div>
            <small>{t(key)}</small>
            <code>{val}</code>
          </div>
          <CopyBtn label={t(key)} value={val} />
        </div>
      ))}
    </div>
  )
}

function Preview({ b, base, lang, publicPath, host, overall, pageTitle }) {
  const { state, t, d } = useDomain()
  const full = location.origin + publicPath,
    link = state.url || full
  const summary = b && overall(b.monitors)
  const items = d.groups?.flatMap((g) => g.items || []) || []
  const list = b?.monitors || []
  const ordered = items.length ? items.map((i) => list.find((m) => m.id === i.id)).filter(Boolean) : list
  return (
    <aside>
      <div className="browser panel">
        <div className="row tools">
          <Address host={host || location.host + publicPath} verified={!!state.url} />
          {state.stage === 'offer' ? (
            <small className="sample">{t('sample')}</small>
          ) : (
            <a
              className="icon"
              aria-label={t('expand')}
              title={t('open')}
              href={link + '?lang=' + lang}
              target="_blank"
              rel="noopener"
            >
              <Maximize2 />
            </a>
          )}
        </div>
        <div className={'domainBoard ' + (d.theme === 'light' ? 'sunny' : 'night')}>
          {d.banner ? (
            <div className="landscape" style={{ backgroundImage: artwork(d.cover) }} />
          ) : (
            <div style={{ height: 40 }} />
          )}
          <div className="identity">
            <Brand d={d} />
            <b>{b?.title || b?.name || pageTitle}</b>
          </div>
          {!state.published ? (
            <p className="publishNote">{t('emptyPage')}</p>
          ) : b ? (
            <>
              <div className={'health ' + (summary.warn || summary.off ? 'attention' : '')}>
                <span className="led" />
                {summary.label}
              </div>
              {!!ordered.length && (
                <div className="history row">
                  <span>{t('days', b.days)}</span>
                  <span>{t('today')}</span>
                </div>
              )}
              {ordered.slice(0, 3).map((m) => (
                <div className="domainService" key={m.id}>
                  <div className="row">
                    <b>{items.find((i) => i.id === m.id)?.name || m.name}</b>
                    {d.percent !== false && (
                      <span>
                        {m.up + m.down
                          ? new Intl.NumberFormat(lang, {
                              style: 'percent',
                              minimumFractionDigits: 2,
                              maximumFractionDigits: 2,
                            }).format(m.up / (m.up + m.down))
                          : base.noData}
                      </span>
                    )}
                  </div>
                  <div className={'bands ' + (m.points.length > 40 ? 'many' : '')} aria-hidden="true">
                    {m.points.map((p, i) => (
                      <i key={i} className={p.down ? 'amber' : p.up ? '' : 'blank'} />
                    ))}
                  </div>
                </div>
              ))}
            </>
          ) : b === undefined ? (
            <LoaderCircle className="spin" />
          ) : (
            <p className="publishNote">{t('apiError')}</p>
          )}
        </div>
      </div>
      {state.published && (
        <div className="original panel">
          <div className="row">
            <b>
              <Link2 />
              {t('original')}
            </b>
            <span>
              <Check />
              {t('always')}
            </span>
          </div>
          <div className="row">
            <a className="link" href={publicPath + '?lang=' + lang} target="_blank" rel="noopener">
              {location.host + publicPath}
            </a>
            <CopyBtn label={t('original')} value={full} />
          </div>
          {d.slug && (
            <div className="row permanent">
              <small>{t('permanent')}</small>
              <CopyBtn label={t('permanent')} value={location.origin + '/s/' + d.id} />
            </div>
          )}
        </div>
      )}
    </aside>
  )
}

function Verification() {
  const { state, t } = useDomain()
  const current = { validating: 0, issuing: 1, routing: 2, ready: 3 }[state.stage]
  if (current == null || !state.published) return null
  return (
    <div className="checks" role="group" aria-label={t('stages')}>
      {['cf', 'tls', 'page'].map((name, i) => (
        <div className="row" key={name}>
          {t(name)}
          {current > i ? (
            <CircleCheck className="yes" aria-label={t('verified')} />
          ) : current < i ? (
            <CircleDashed aria-label={t('waiting')} />
          ) : state.issue ? (
            <AlertTriangle className="no" aria-label={t('attention')} />
          ) : (
            <LoaderCircle className="spin" aria-label={t('checking')} />
          )}
        </div>
      ))}
    </div>
  )
}
function Quote({ contact, input, change, host, sample }) {
  const { t, d, state } = useDomain()
  const [error, setError] = useState(false)
  const field = useRef()
  // Use the permanent public reference, never a private page or an owner's email.
  const reference = state.published ? location.origin + '/s/' + d.id : t('workspace') + ' · ' + d.id
  const draft = quoteDraft(t, contact, host, reference)
  const validate = () => {
    if (host !== null) return true
    setError(true)
    field.current.focus()
    return false
  }
  return (
    <div>
      <section className="panel quote">
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault()
            if (validate()) window.location.href = draft.href
          }}
        >
          <Diagram d={d} />
          <div className="explain">
            <h2>{t('quote')}</h2>
            <p>{t('quoteInfo')}</p>
          </div>
          <div className="entry">
            <label className="row" htmlFor="sub">
              {t('preferred')}
              <small>{t('optional')}</small>
            </label>
            <div className={'input' + (error ? ' error' : '')}>
              <Globe2 />
              <span>https://</span>
              <input
                ref={field}
                id="sub"
                type="text"
                autoComplete="off"
                maxLength={242}
                autoCapitalize="none"
                inputMode="url"
                spellCheck="false"
                placeholder={sample}
                aria-invalid={error}
                aria-describedby={error ? 'sub-error' : undefined}
                value={input}
                onChange={(e) => {
                  setError(false)
                  change(e.target.value)
                }}
              />
            </div>
            {error && (
              <p role="alert" id="sub-error">
                {t('invalid')}
              </p>
            )}
          </div>
          <div className="domainActions">
            <CopyBtn
              key={draft.text}
              label={t('copyRequest')}
              value={draft.text}
              showLabel
              validate={validate}
            />
            <button type="submit" className="primary">
              <Mail />
              {t('draft')}
            </button>
          </div>
        </form>
      </section>
      <p className="warning">
        <Info />
        {t('draftNote', contact)}
      </p>
    </div>
  )
}

function Wizard({ input, run, error, busy, remove }) {
  const { t, state: s, d, lang } = useDomain()
  const step = stepByStage[s.stage],
    done = !!s.url,
    first = step === 1,
    txt = step === 2
  const issue = error || (!s.published ? 'emptyPage' : s.issue)
  const diagnostic =
    { miss: 'mfix', wrong: 'badCname', lost: 'lfix', blocked: 'blockedInfo', api: 'apiError' }[issue] ||
    issue
  const heading = done
    ? 'ok'
    : s.stage === 'removing'
      ? 'removing'
      : first
        ? 'step1'
        : txt
          ? 'step2'
          : step === 3
            ? 'step3'
            : issue === 'blocked'
              ? 'blocked'
              : 'issued'
  const intro = first
    ? 'hint'
    : txt
      ? 'ownhint'
      : step === 3
        ? 'dnshint'
        : done
          ? 'renew'
          : step === 4 && s.stage !== 'removing' && !issue
            ? 'loading'
            : ''
  const hideCheck = s.stage === 'creating' || s.stage === 'removing' || !s.published
  const primary = busy
    ? 'checking'
    : first
      ? 'start'
      : done
        ? 'open'
        : s.local
          ? s.issue
            ? 'fix'
            : txt
              ? 'localTxt'
              : 'localDns'
          : issue
            ? 'retry'
            : 'check'
  const submit = (e) => {
    e.preventDefault()
    if (busy || done || hideCheck) return
    run(first ? 'start' : 'check', first ? '' : s.local ? (txt ? 'verify' : 'connect') : '')
  }
  return (
    <section className="panel wizard" data-state={s.stage}>
      <Stepper step={step} done={done} error={!!issue} />
      <form onSubmit={submit} noValidate>
        {first && <Diagram d={d} />}
        {step === 4 && (
          <div className={'seal ' + (issue ? 'bad' : '')}>
            {done ? <ShieldCheck /> : issue ? <ShieldAlert /> : <LoaderCircle className="spin" />}
          </div>
        )}
        <div className="explain" aria-live="polite">
          <h2>{t(heading)}</h2>
          {step === 4 && (
            <div className="url">
              <Address host={s.host} verified={done} />
              {done && <CopyBtn label={t('domain')} value={s.url} />}
            </div>
          )}
          {intro && <p>{t(intro)}</p>}
        </div>
        {first ? (
          <div className="entry">
            <label htmlFor="sub">{t('sub')}</label>
            <div className={'input ' + (error ? 'error' : '')}>
              <Globe2 />
              <span>https://</span>
              <input
                id="sub"
                type="text"
                autoComplete="off"
                readOnly
                spellCheck="false"
                autoCapitalize="none"
                inputMode="url"
                value={input}
                aria-invalid={!!error}
              />
            </div>
          </div>
        ) : step < 4 ? (
          s.stage !== 'creating' && <Fields txt={txt} />
        ) : (
          <Verification />
        )}
        {issue && (
          <div className="domainNotice" role="alert">
            <AlertTriangle />
            <div>
              {['miss', 'wrong', 'lost'].includes(issue) && <b>{t(issue)}</b>}
              <p>{t(diagnostic)}</p>
            </div>
          </div>
        )}
        <div className="domainActions">
          {!first && (
            <button
              className="secondary"
              type="button"
              disabled={busy}
              onClick={() => (s.stage === 'txt' ? run('remove') : remove(true))}
            >
              {s.live && <Unlink />}
              {t(s.live ? 'unlink' : 'stop')}
            </button>
          )}
          {done ? (
            <a className="primary" href={s.url + '?lang=' + lang} target="_blank" rel="noopener">
              {t('open')}
              <ArrowUpRight />
            </a>
          ) : (
            !hideCheck && (
              <button type="submit" className="primary" disabled={busy}>
                {busy && <LoaderCircle className="spin" />}
                {t(primary, txt ? 'TXT' : step === 3 ? 'DNS' : 'HTTPS')}
                {!busy && <ArrowRight />}
              </button>
            )
          )}
        </div>
      </form>
    </section>
  )
}
export function Domains({ api, b, lang, base, spaces, changeSpace, overall }) {
  const t = translator(lang),
    endpoint = '/api/spaces/' + b.id + '/domain',
    contact = b.settings.domainContact,
    published = !!b.settings.public?.length
  const [technical, set] = useState(null),
    [board, preview] = useState(),
    [input, edit] = useState(''),
    [error, fail] = useState(''),
    [busy, lock] = useState(false),
    [dialog, remove] = useState(false),
    [confirmed, confirm] = useState(false)
  const state = contact ? { stage: 'offer', published } : technical
  const sample = 'status.' + (b.design?.slug || 'studio') + '.example'
  const host = suggestedHost(input)
  const pending = useRef(false),
    seq = useRef(0)
  const close = () => {
    remove(false)
    confirm(false)
  }
  const refresh = async () => {
    if (pending.current) return
    const ticket = ++seq.current
    try {
      const v = await api(endpoint)
      if (ticket === seq.current) set(v)
    } catch {
      if (ticket === seq.current) fail('apiError')
    }
  }
  useEffect(() => {
    let active = true
    if (published)
      api('/api/boards/public/' + b.id)
        .then((data) => {
          if (active) preview(data)
        })
        .catch(() => {
          if (active) preview(null)
        })
    if (contact)
      return () => {
        active = false
      }
    refresh()
    const interval = setInterval(() => {
      if (!document.hidden) refresh()
    }, 10000)
    return () => {
      active = false
      seq.current++
      clearInterval(interval)
    }
  }, [endpoint, b.settings.revision, contact, published])
  const run = async (action, simulation = '') => {
    if (pending.current) return
    seq.current++
    pending.current = true
    lock(true)
    fail('')
    try {
      const updated = await api(endpoint, {
        action,
        revision: state.revision,
        host: action === 'start' ? b.settings.domainHost : '',
        simulation,
      })
      set(updated)
    } catch (e) {
      const code = ['invalid', 'taken', 'busy', 'conflict', 'emptyPage'].includes(e.message)
        ? e.message
        : 'apiError'
      fail(code)
      if (code === 'conflict') set(await api(endpoint).catch(() => state))
    } finally {
      pending.current = false
      lock(false)
      close()
    }
  }
  const d = { ...(board?.design || b.design), id: b.id },
    step = stepByStage[state?.stage]
  const scenarios = ['txt', 'reverify'].includes(state?.stage)
    ? ['miss']
    : state?.stage === 'dns'
      ? ['wrong', 'blocked']
      : state?.stage === 'ready'
        ? ['lost', 'blocked']
        : []
  return (
    <context.Provider value={{ state, t, d, lang }}>
      <style>{css}</style>
      <main className="sd-domains">
        <div className="domainTop">
          <a href="#/paginas">
            <ArrowLeft />
            {t('back')}
          </a>
          <div>
            <select
              aria-label={t('workspace')}
              value={b.id}
              onChange={(e) => changeSpace(e.target.value)}
              disabled={busy}
            >
              {spaces.map((x) => (
                <option key={x.id} value={x.id}>
                  {x.name}
                </option>
              ))}
            </select>
          </div>
        </div>
        <div className="intro row">
          <div>
            {contact && <div className="eyebrow">{t('paid')}</div>}
            <h1>{t('title')}</h1>
            <p>{t(contact ? 'introQuote' : 'desc', b.name)}</p>
          </div>
          {state?.local && (
            <div className="lab">
              <span>{t('lab')}</span>
              {scenarios.length > 0 && (
                <select
                  aria-label={t('scenes')}
                  value=""
                  disabled={busy}
                  onChange={(e) => run('check', e.target.value)}
                >
                  <option value="" disabled>
                    {t('scenes')}
                  </option>
                  {scenarios.map((x) => (
                    <option value={x} key={x}>
                      {t(x)}
                    </option>
                  ))}
                </select>
              )}
            </div>
          )}
        </div>
        {state ? (
          <div className="layout">
            {contact ? (
              <Quote contact={contact} input={input} change={edit} host={host} sample={sample} />
            ) : (
              <div>
                <Wizard input={b.settings.domainHost} run={run} busy={busy} error={error} remove={remove} />
                <p className="warning">
                  <Info />
                  {state.local ? t('demo') : t('expires')}
                </p>
                {step === 4 && state.stage === 'ready' && (
                  <button type="button" className="recheck" disabled={busy} onClick={() => run('check')}>
                    <RefreshCw />
                    {t('check', 'HTTPS')}
                  </button>
                )}
              </div>
            )}
            <Preview
              b={board}
              pageTitle={b.settings.publicTitle || b.name}
              base={base}
              lang={lang}
              host={contact ? host || sample : state.host || b.settings.domainHost}
              overall={overall}
              publicPath={'/s/' + (d.slug || b.id)}
            />
          </div>
        ) : error ? (
          <p role="alert">
            {t('apiError')}{' '}
            <button
              onClick={() => {
                fail('')
                refresh()
              }}
            >
              {t('retry')}
            </button>
          </p>
        ) : (
          <LoaderCircle className="spin" />
        )}
        {dialog && (
          <Dialog kind="disconnect" name={t('remove')} close={close}>
            <p>{t('removeHint', state.host)}</p>
            <label>
              <input type="checkbox" checked={confirmed} onChange={(e) => confirm(e.target.checked)} />
              {t(state.local ? 'removed' : 'removeReal')}
            </label>
            <div className="domainActions">
              <button type="button" onClick={close}>
                {t('cancel')}
              </button>
              <button className="danger" disabled={!confirmed || busy} onClick={() => run('remove')}>
                {t('unlink')}
              </button>
            </div>
          </Dialog>
        )}
      </main>
    </context.Provider>
  )
}
