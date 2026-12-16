// This is only a hint for a quote. No DNS lookup or ownership check happens here.
export function suggestedHost(input) {
  if (!input.trim()) return ''
  const host = input.trim().toLowerCase().replace(/\.$/, '')
  if (host.endsWith('.')) return null
  if (/[^\p{L}\p{N}\p{M}.-]/u.test(host)) return null
  try {
    const ascii = new URL('https://' + host).hostname
    const labels = ascii.split('.')
    if (
      ascii.length > 241 ||
      labels.length < 3 ||
      /^\d+$/.test(labels.at(-1)) ||
      labels.some((s) => !/^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(s))
    )
      return null
    return host
  } catch {
    return null
  }
}

export function quoteDraft(t, contact, host, reference) {
  const subject = 'StatusDrop · ' + t('subject')
  const body = [t('message'), host && t('requestHost', host), reference, t('thanks')]
    .filter(Boolean)
    .join('\r\n\r\n')
  return {
    href:
      'mailto:' + contact + '?subject=' + encodeURIComponent(subject) + '&body=' + encodeURIComponent(body),
    text: body,
  }
}
