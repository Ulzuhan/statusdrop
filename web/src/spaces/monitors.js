// Shared by the owner, team, public reader and design preview.
export function monitorState(m) {
  if (!m.active) return 'paused'
  if (m.issues.some((i) => !i.closed)) return 'degraded'
  if (!m.last) return 'noData'
  return m.stale ? 'stale' : 'healthy'
}

export function coverage(monitors) {
  if (!monitors.length) return 'emptyPage'
  if (monitors.some((m) => m.issues.some((i) => !i.closed))) return 'partial'
  const states = monitors.map(monitorState)
  if (states.every((s) => s === 'paused')) return 'paused'
  if (states.every((s) => s === 'noData')) return 'noChecks'
  if (states.every((s) => s === 'stale')) return 'stale'
  return states.every((s) => s === 'healthy') ? 'ready' : 'partialPause'
}

export function intervals(current) {
  const choices = [30, 60, 300, 900, 1800, 3600]
  if (current && !choices.includes(current)) choices.push(current)
  return choices.sort((a, b) => a - b)
}

// A bare public hostname may be pasted. Keep the path as entered. The
// backend independently validates the target and restricts the probe.
export function monitorTarget(raw) {
  const input = raw.trim()
  if (!input || /[\s\\?#]/.test(input)) return null
  const value = /^https:\/\//i.test(input) ? input : 'https://' + input
  const authority = value.slice(8).split('/')[0]
  if (!authority || authority.includes('@') || (authority.includes(':') && !authority.endsWith(':443')))
    return null
  try {
    const url = new URL(value)
    const host = url.hostname.replace(/\.$/, '')
    if (
      url.port ||
      !host.includes('.') ||
      /^\d+(\.\d+){3}$/.test(host) ||
      /\.(local|localhost)$/.test(host) ||
      host.split('.').some((s) => !/^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(s))
    )
      return null
    const target = 'https://' + url.host + value.slice(8 + authority.length)
    return new TextEncoder().encode(target).length <= 2048 ? target : null
  } catch {
    return null
  }
}
