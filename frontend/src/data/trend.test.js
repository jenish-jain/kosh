import { describe, it, expect } from 'vitest'
import { inRange, change, hasBreakdown, assetsOf, byMonth } from './trend.js'

const old = (month, value) => ({ month, value })
const row = (month, mf, fixed, invested, loans = 0) =>
  ({ month, mf, fixed, invested, loans, value: mf + fixed - loans })

describe('inRange', () => {
  const h = Array.from({ length: 20 }, (_, i) => old('m' + i, i))
  it('keeps N months of change plus the starting month', () => {
    expect(inRange(h, '6M')).toHaveLength(7)
    expect(inRange(h, '1Y')).toHaveLength(13)
    expect(inRange(h, '1Y')[12].month).toBe('m19')
    expect(inRange(h, 'All')).toHaveLength(20)
  })
  it('copes with short or missing history', () => {
    expect(inRange(h.slice(0, 3), '1Y')).toHaveLength(3)
    expect(inRange(undefined, '6M')).toEqual([])
  })
})

describe('change', () => {
  it('splits the change into money put in, growth and loans paid', () => {
    const c = change([row('Jan', 100, 50, 120, 30), row('Jun', 160, 60, 170, 20)])
    expect(c.total).toBe(200 - 120)
    expect(c.pct).toBeCloseTo(80 / 120)
    expect(c.putIn).toBe(50)
    expect(c.growth).toBe((220 - 170) - (150 - 120))
    expect(c.loanPaid).toBe(10)
    expect(c.putIn + c.growth + c.loanPaid).toBe(c.total)
  })
  it('gives only the total when either end predates the breakdown', () => {
    const c = change([old('Jan', 100), row('Jun', 160, 0, 120)])
    expect(c).toEqual({ total: 60, pct: 0.6, putIn: null, growth: null, loanPaid: null })
  })
  it('needs two months', () => {
    expect(change([old('Jan', 1)])).toBeNull()
  })
})

describe('hasBreakdown', () => {
  it('tells new rows from total-only ones', () => {
    expect(hasBreakdown(old('Jan', 100))).toBe(false)
    expect(hasBreakdown(row('Jan', 10, 0, 0))).toBe(true)
    expect(assetsOf(row('Jan', 10, 5, 0))).toBe(15)
  })
})

describe('byMonth', () => {
  it('keeps the last row written for each month, in order', () => {
    const h = [old('Jun 26', 1), old('Jun 26', 2), old('Jul 26', 3), old('Aug 26', 4), old('Aug 26', 5)]
    expect(byMonth(h).map(r => [r.month, r.value])).toEqual([['Jun 26', 2], ['Jul 26', 3], ['Aug 26', 5]])
    expect(byMonth(undefined)).toEqual([])
  })
})
