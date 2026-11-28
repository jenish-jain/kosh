import { daysLeft } from './countdown.js'

// The deposit "name" field is the bank / institution (see AddModal), but
// people often type "HDFC Bank FD" for one deposit and "HDFC Bank" for the
// next. Strip deposit-kind suffixes so both land in the same bucket.
const KIND_SUFFIX = /\s*[-–(]?\s*\b(fixed deposit|recurring deposit|deposit|fd|rd)\b\s*\)?\s*$/i

export function institutionOf(name) {
  const label = (name || '').trim().replace(KIND_SUFFIX, '').trim()
  return label || 'Unnamed'
}

// groupByInstitution(rows) — one entry per bank, sorted by invested desc:
//   { key, label, count, matured, invested, value, earned }
// "invested" and "value" use the same fields as the table totals
// (principal, current_value), so the per-bank figures sum to the TotalsBar.
export function groupByInstitution(rows) {
  const byKey = new Map()
  for (const r of rows) {
    const label = institutionOf(r.name)
    const key = label.toLowerCase().replace(/\s+/g, ' ')
    let g = byKey.get(key)
    if (!g) {
      g = { key, label, count: 0, matured: 0, invested: 0, value: 0, earned: 0 }
      byKey.set(key, g)
    }
    const dl = daysLeft(r.matures)
    g.count += 1
    if (dl !== null && dl < 0) g.matured += 1
    g.invested += r.principal || 0
    g.value += r.current_value || 0
  }
  return [...byKey.values()]
    .map(g => ({ ...g, earned: g.value - g.invested }))
    .sort((a, b) => b.invested - a.invested)
}
