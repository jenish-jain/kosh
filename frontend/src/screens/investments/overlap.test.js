import { describe, it, expect } from 'vitest'
import { fundOverlap, overlapOf, shortFund } from './overlap.js'

const H = (isin, name, sector, weight, kind = 'equity') => ({ isin, name, sector, weight, kind })

const holdings = [
  { fund: 'Alpha Flexi Cap Fund', as_of: '2026-10-31', holdings: [
    H('INE1', 'HDFC Bank Limited', 'Banks', 0.10),
    H('INE2', 'ICICI Bank Limited', 'Banks', 0.08),
    H('INE3', 'Infosys Limited', 'IT - Software', 0.05),
    H('US1', 'Alphabet Inc', 'Software', 0.04, 'foreign'),
    H('INE9', 'Arbitrage Co', 'Finance', 0.02, 'hedged'),
  ] },
  { fund: 'Beta Nifty 50 Index Fund', as_of: '2026-09-30', holdings: [
    H('INE1', 'HDFC BANK LTD', 'Banks', 0.12),
    H('INE2', 'ICICI BANK LTD', 'Banks', 0.09),
    H('INE4', 'RELIANCE INDUSTRIES LTD', 'Petroleum Products', 0.08),
  ] },
  { fund: 'Gamma Overnight Fund', as_of: '2026-10-31', holdings: [] },
]

const mf = [
  { name: 'Alpha Flexi Cap Fund', current: 100000, sip: 5000, category: 'Equity', member: 'you' },
  { name: 'Alpha Flexi Cap Fund', current: 100000, sip: 0, category: 'Equity', member: 'mom' },
  { name: 'Beta Nifty 50 Index Fund', current: 100000, sip: 10000, category: 'Equity', member: 'you' },
  { name: 'Gamma Overnight Fund', current: 50000, sip: 0, category: 'Debt', member: 'you' },
  { name: 'Delta ELSS', current: 20000, sip: 0, category: 'ELSS', member: 'you' },
  { name: 'Epsilon Gilt', current: 30000, sip: 0, category: 'Debt', member: 'you' },
]

describe('overlapOf', () => {
  it('sums the smaller weight of each shared stock', () => {
    const a = new Map([['X', 0.1], ['Y', 0.2], ['Z', 0.05]])
    const b = new Map([['X', 0.3], ['Y', 0.1]])
    const r = overlapOf(a, b)
    expect(r.common).toBe(2)
    expect(r.overlap).toBeCloseTo(0.2)
  })
})

describe('fundOverlap', () => {
  const v = fundOverlap(mf, holdings, 'value')

  it('merges a fund held by several members', () => {
    expect(v.funds.map(f => [f.name, f.amount])).toEqual([
      ['Alpha Flexi Cap Fund', 200000],
      ['Beta Nifty 50 Index Fund', 100000],
    ])
    expect(v.amount).toBe(300000)
  })

  it('separates funds without a portfolio from debt funds that need none', () => {
    expect(v.missing).toEqual(['Delta ELSS'])
    expect(v.noStocks).toEqual(['Gamma Overnight Fund'])
  })

  it('looks through to each stock, matched by ISIN', () => {
    const hdfc = v.stocks.find(s => s.isin === 'INE1')
    expect(hdfc.amount).toBeCloseTo(200000 * 0.10 + 100000 * 0.12)
    expect(hdfc.share).toBeCloseTo(32000 / 300000)
    expect(hdfc.funds).toEqual(['Alpha Flexi Cap Fund', 'Beta Nifty 50 Index Fund'])
    expect(hdfc.name).toBe('HDFC Bank Limited')
    expect(v.stocks[0].isin).toBe('INE1')
  })

  it('tidies names only one AMC shouts', () => {
    expect(v.stocks.find(s => s.isin === 'INE4').name).toBe('Reliance Industries Ltd')
  })

  it('counts foreign stocks but not arbitrage positions', () => {
    expect(v.stocks.some(s => s.isin === 'US1')).toBe(true)
    expect(v.stocks.some(s => s.isin === 'INE9')).toBe(false)
  })

  it('totals by sector', () => {
    const banks = v.sectors.find(s => s.sector === 'Banks')
    expect(banks.amount).toBeCloseTo(200000 * 0.18 + 100000 * 0.21)
    expect(v.sectors[0].sector).toBe('Banks')
  })

  it('scores each pair of funds', () => {
    expect(v.pairs).toHaveLength(1)
    expect(v.pairs[0].common).toBe(2)
    expect(v.pairs[0].overlap).toBeCloseTo(0.10 + 0.08)
  })

  it('reports the stalest portfolio date', () => {
    expect(v.oldestAsOf).toBe('2026-09-30')
  })

  it('weighs by monthly SIP when asked', () => {
    const s = fundOverlap(mf, holdings, 'sip')
    expect(s.funds.map(f => [f.name, f.amount])).toEqual([
      ['Beta Nifty 50 Index Fund', 10000],
      ['Alpha Flexi Cap Fund', 5000],
    ])
    // Funds with no SIP running don't count as missing either.
    expect(s.missing).toEqual([])
  })

  it('copes with no imported portfolios', () => {
    const e = fundOverlap(mf, undefined)
    expect(e.funds).toEqual([])
    expect(e.stocks).toEqual([])
    expect(e.missing).toEqual(['Alpha Flexi Cap Fund', 'Beta Nifty 50 Index Fund', 'Delta ELSS'])
  })
})

describe('shortFund', () => {
  it('drops plan and option words', () => {
    expect(shortFund('Axis Focused Direct Plan Growth')).toBe('Axis Focused')
    expect(shortFund('Parag Parikh Flexi Cap Fund Direct Growth')).toBe('Parag Parikh Flexi Cap')
    expect(shortFund('HDFC Nifty 50 Index Fund - Direct Plan - Growth Option')).toBe('HDFC Nifty 50 Index')
    expect(shortFund('Fund')).toBe('Fund')
  })
})
