import { describe, it, expect } from 'vitest'
import { institutionOf, groupByInstitution } from './fixedByBank.js'

describe('institutionOf', () => {
  it('strips deposit-kind suffixes', () => {
    expect(institutionOf('HDFC Bank FD')).toBe('HDFC Bank')
    expect(institutionOf('SBI Fixed Deposit')).toBe('SBI')
    expect(institutionOf('ICICI - RD')).toBe('ICICI')
    expect(institutionOf('Axis (FD)')).toBe('Axis')
    expect(institutionOf('  Kotak  ')).toBe('Kotak')
  })
  it('does not strip letters inside a bank name', () => {
    expect(institutionOf('IDFC')).toBe('IDFC')
    expect(institutionOf('Bandhan')).toBe('Bandhan')
    expect(institutionOf('Oxford Co-op')).toBe('Oxford Co-op')
    expect(institutionOf('Bedford')).toBe('Bedford')
  })
  it('falls back for empty names', () => {
    expect(institutionOf('')).toBe('Unnamed')
    expect(institutionOf(undefined)).toBe('Unnamed')
    expect(institutionOf('FD')).toBe('Unnamed')
  })
})

describe('groupByInstitution', () => {
  const rows = [
    { name: 'HDFC Bank FD', principal: 100000, current_value: 107000, matures: '2000-01-01' },
    { name: 'hdfc bank',    principal: 50000,  current_value: 52000,  matures: '2999-01-01' },
    { name: 'SBI',          principal: 200000, current_value: 214000, matures: '2999-01-01' },
  ]

  it('merges the same bank regardless of suffix and case', () => {
    const g = groupByInstitution(rows)
    expect(g).toHaveLength(2)
    const hdfc = g.find(x => x.key === 'hdfc bank')
    expect(hdfc).toMatchObject({ count: 2, matured: 1, invested: 150000, value: 159000, earned: 9000 })
  })

  it('sorts by invested, largest first', () => {
    expect(groupByInstitution(rows).map(g => g.label)).toEqual(['SBI', 'HDFC Bank'])
  })

  it('sums to the table totals', () => {
    const g = groupByInstitution(rows)
    expect(g.reduce((a, x) => a + x.invested, 0)).toBe(350000)
    expect(g.reduce((a, x) => a + x.value, 0)).toBe(373000)
  })
})
