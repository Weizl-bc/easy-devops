const ANSI_FG: Record<number, string> = {
  30: '#64748b',
  31: '#f87171',
  32: '#4ade80',
  33: '#facc15',
  34: '#60a5fa',
  35: '#c084fc',
  36: '#22d3ee',
  37: '#e2e8f0',
  90: '#94a3b8',
  91: '#fca5a5',
  92: '#86efac',
  93: '#fde047',
  94: '#93c5fd',
  95: '#d8b4fe',
  96: '#67e8f9',
  97: '#f8fafc',
}

function escapeHTML(str: string): string {
  return str
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/**
 * Safely converts raw log text containing ANSI escape codes into escaped HTML spans.
 */
export function renderAnsiToHTML(raw: string): string {
  const esc = escapeHTML(raw)
  // eslint-disable-next-line no-control-regex
  const re = /\u001b\[([0-9;]*)m/g
  let out = ''
  let lastIndex = 0
  let fg = ''
  let bold = false
  let spanOpen = false

  const closeSpan = () => {
    if (spanOpen) {
      out += '</span>'
      spanOpen = false
    }
  }
  const openSpan = () => {
    const styles: string[] = []
    if (fg) styles.push(`color:${fg}`)
    if (bold) styles.push('font-weight:700')
    if (styles.length > 0) {
      out += `<span style="${styles.join(';')}">`
      spanOpen = true
    }
  }

  let match: RegExpExecArray | null
  while ((match = re.exec(esc)) !== null) {
    out += esc.slice(lastIndex, match.index)
    lastIndex = re.lastIndex
    const codes = (match[1] || '0').split(';').map((s) => Number(s || 0))
    closeSpan()
    for (const code of codes) {
      if (code === 0) {
        fg = ''
        bold = false
      } else if (code === 1) {
        bold = true
      } else if (code === 22) {
        bold = false
      } else if (code === 39) {
        fg = ''
      } else if (ANSI_FG[code]) {
        fg = ANSI_FG[code]
      }
    }
    openSpan()
  }
  out += esc.slice(lastIndex)
  closeSpan()
  return out
}

export function stripAnsi(raw: string): string {
  // eslint-disable-next-line no-control-regex
  return raw.replace(/\u001b\[[0-9;]*m/g, '')
}
