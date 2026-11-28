// Net-worth trend from the History tab: one row per month, appended by the
// backend the first time the data is read each month. Rows from before
// Nov 2026 carry only a total; newer ones split it by asset class and
// record what the assets cost (invested), which separates money put in
// from market growth.

import { ED_ORDER } from './constants.js'

export const CLASSES = ED_ORDER // mf, stocks, fixed, nps, insurance, metals

export const RANGES = { '6M': 6, '1Y': 12, All: Infinity }

export const assetsOf = r => CLASSES.reduce((t, k) => t + (r[k] || 0), 0)

// A row has a breakdown once any class or its cost was recorded.
export const hasBreakdown = r => (r.invested || 0) > 0 || assetsOf(r) > 0

// byMonth keeps one row per month: the last one written. Older sheets can
// hold several rows for a month (written before the snapshot checked for
// one, or added by hand).
export function byMonth(history) {
  const last = new Map()
  ;(history || []).forEach((r, i) => last.set(r.month, i))
  return (history || []).filter((r, i) => last.get(r.month) === i)
}

// The last N months plus the one before them, so "1Y" spans 12 changes.
export function inRange(history, range) {
  const rows = byMonth(history)
  const n = RANGES[range] ?? Infinity
  return n === Infinity ? rows : rows.slice(Math.max(0, rows.length - n - 1))
}

// change(rows) — how net worth moved from the first row to the last.
//   total     net-worth change
//   pct       as a share of the starting net worth (null if it started ≤ 0)
//   putIn     money added to assets (change in their cost), when both ends know it
//   growth    market growth: change in (assets − cost)
//   loanPaid  outstanding loans paid down (positive) over the range
// putIn/growth/loanPaid are null when either end predates the breakdown.
export function change(rows) {
  if (!rows || rows.length < 2) return null
  const a = rows[0], b = rows[rows.length - 1]
  const total = (b.value || 0) - (a.value || 0)
  const pct = a.value > 0 ? total / a.value : null
  if (!hasBreakdown(a) || !hasBreakdown(b)) return { total, pct, putIn: null, growth: null, loanPaid: null }
  const putIn = (b.invested || 0) - (a.invested || 0)
  const growth = (assetsOf(b) - (b.invested || 0)) - (assetsOf(a) - (a.invested || 0))
  const loanPaid = (a.loans || 0) - (b.loans || 0)
  return { total, pct, putIn, growth, loanPaid }
}
