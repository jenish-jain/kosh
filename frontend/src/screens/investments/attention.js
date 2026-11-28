// Pure helpers behind the "Needs attention" strip, the deposit maturity
// ladder and the deposit-insurance check. All take an optional `from` date so
// tests don't depend on the clock.
import { nextPremiumDue } from '../../data/schedule.js'
import { memberOf } from '../../data/aggregate.js'
import { INSURANCE_URGENCY_DAYS } from '../../data/constants.js'
import { fmtCompact } from '../../data/format.js'
import { institutionOf } from './fixedByBank.js'

// DICGC insures up to ₹5L per depositor per bank (principal + interest,
// across all of that person's accounts at the bank).
export const DICGC_LIMIT = 500000
// How far ahead the strip looks for upcoming deposit maturities.
export const MATURING_SOON_DAYS = 30

const MS_DAY = 864e5
// Whole calendar days from `from` to a date. Sheet dates ("YYYY-MM-DD") parse
// as UTC midnight while `from` is local, so compare calendar days, not instants.
const dayIndex = d => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) / MS_DAY
const daysBetween = (dateStr, from) => {
  if (!dateStr) return null
  const t = Date.parse(String(dateStr).slice(0, 10))
  if (isNaN(t)) return null
  return t / MS_DAY - dayIndex(from)
}
const valueOf = r => r.current_value || r.principal || 0
const plural = (n, word) => `${n} ${word}${n === 1 ? '' : 's'}`

// depositInsuranceGaps(rows, data) — one entry per (member, bank) whose
// tracked deposits exceed the DICGC limit, largest excess first. Only counts
// deposits recorded in Kosh; savings balances at the same bank also count
// towards the real limit, so this is a lower bound.
export function depositInsuranceGaps(rows, data) {
  const by = new Map()
  for (const r of rows) {
    const bank = institutionOf(r.name)
    const key = `${r.member}|${bank.toLowerCase()}`
    const g = by.get(key) || { member: r.member, memberName: memberOf(data, r.member)?.name || r.member, bank, value: 0 }
    g.value += valueOf(r)
    by.set(key, g)
  }
  return [...by.values()]
    .filter(g => g.value > DICGC_LIMIT)
    .map(g => ({ ...g, excess: g.value - DICGC_LIMIT }))
    .sort((a, b) => b.excess - a.excess)
}

// maturityLadder(rows) — deposits bucketed by when they mature:
//   matured first, then each of the next 12 months that has a maturity, then
//   later ones by year. Each bucket: { key, label, total, count, matured }.
export function maturityLadder(rows, from = new Date()) {
  // Months are compared as year*12+month so timezones can't shift a bucket.
  const horizon = from.getFullYear() * 12 + from.getMonth() + 12
  const MON = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec']
  const buckets = new Map()
  const add = (key, label, sort, matured, r) => {
    const b = buckets.get(key) || { key, label, sort, total: 0, count: 0, matured }
    b.total += valueOf(r)
    b.count += 1
    buckets.set(key, b)
  }
  for (const r of rows) {
    const dl = daysBetween(r.matures, from)
    if (dl === null) continue
    if (dl < 0) { add('matured', 'Matured', '0', true, r); continue }
    const [y, m] = r.matures.slice(0, 7).split('-').map(Number)
    if (y * 12 + m - 1 < horizon) {
      const ym = `${y}-${String(m).padStart(2, '0')}`
      add(ym, `${MON[m - 1]} ${y}`, '1' + ym, false, r)
    } else {
      add(`y${y}`, String(y), '2' + y, false, r)
    }
  }
  return [...buckets.values()].sort((a, b) => a.sort.localeCompare(b.sort))
}

// attentionItems(data, h, from) — the action list for the top of Investments.
// `h` is holdingsFor(data, memberId). Each item:
//   { key, tone: 'neg'|'warn', title, short, detail, tab }
// `short` is the few-word form used when the strip is collapsed.
export function attentionItems(data, h, from = new Date()) {
  const items = []

  const fixed = h.fixed.map(r => ({ r, dl: daysBetween(r.matures, from) }))
  const matured = fixed.filter(x => x.dl !== null && x.dl < 0)
  if (matured.length) {
    const total = matured.reduce((a, x) => a + valueOf(x.r), 0)
    items.push({
      key: 'fd-matured', tone: 'neg', tab: 'fixed',
      title: `${plural(matured.length, 'deposit')} matured · ${fmtCompact(total)}`,
      short: `${plural(matured.length, 'deposit')} matured`,
      detail: 'Renew or reinvest: ' + matured.map(x => x.r.name).join(', '),
    })
  }

  const soon = fixed
    .filter(x => x.dl !== null && x.dl >= 0 && x.dl <= MATURING_SOON_DAYS)
    .sort((a, b) => a.dl - b.dl)
  if (soon.length) {
    const total = soon.reduce((a, x) => a + valueOf(x.r), 0)
    items.push({
      key: 'fd-soon', tone: 'warn', tab: 'fixed',
      title: `${plural(soon.length, 'deposit')} maturing in ${MATURING_SOON_DAYS} days · ${fmtCompact(total)}`,
      short: `${plural(soon.length, 'deposit')} maturing soon`,
      detail: soon.map(x => `${x.r.name} (${x.dl === 0 ? 'today' : x.dl + 'd'})`).join(', '),
    })
  }

  const premiums = h.insurance
    .map(r => {
      const due = nextPremiumDue(r, from)
      return { r, dl: due ? dayIndex(due) - dayIndex(from) : null }
    })
    .filter(x => x.dl !== null && x.dl >= 0 && x.dl < INSURANCE_URGENCY_DAYS)
    .sort((a, b) => a.dl - b.dl)
  if (premiums.length) {
    const total = premiums.reduce((a, x) => a + (x.r.premium || 0), 0)
    items.push({
      key: 'premium-due', tone: 'warn', tab: 'insurance',
      title: `${plural(premiums.length, 'premium')} due in ${INSURANCE_URGENCY_DAYS} days · ${fmtCompact(total)}`,
      short: `${plural(premiums.length, 'premium')} due`,
      detail: premiums.map(x => `${x.r.name} (${x.dl === 0 ? 'today' : x.dl + 'd'})`).join(', '),
    })
  }

  const gaps = depositInsuranceGaps(h.fixed, data)
  if (gaps.length) {
    const excess = gaps.reduce((a, g) => a + g.excess, 0)
    items.push({
      key: 'dicgc', tone: 'warn', tab: 'fixed',
      title: `${fmtCompact(excess)} above the ₹5L deposit-insurance cover`,
      short: `${fmtCompact(excess)} above ₹5L cover`,
      detail: gaps.map(g => `${g.memberName} at ${g.bank}: ${fmtCompact(g.value)}`).join(', '),
    })
  }

  return items
}
