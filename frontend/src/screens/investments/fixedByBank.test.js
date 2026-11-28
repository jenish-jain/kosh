import { describe, it, expect } from 'vitest'
import { institutionOf, groupByInstitution } from './fixedByBank.js'

describe('institutionOf', () => {
  it('maps product variants of a known bank to one name', () => {
    for (const n of ['Axis Bank', 'Axis Bank ARIC', 'Axis Bank ARD', 'AXIS', 'Axis (FD)'])
      expect(institutionOf(n)).toBe('Axis Bank')
    for (const n of ['DCB', 'DCB Bank Resident RIC', 'dcb bank fd'])
      expect(institutionOf(n)).toBe('DCB Bank')
    expect(institutionOf('HDFC Bank FD')).toBe('HDFC Bank')
    expect(institutionOf('SBI Fixed Deposit')).toBe('State Bank of India')
    expect(institutionOf('State Bank of India RD')).toBe('State Bank of India')
    expect(institutionOf('ICICI - RD')).toBe('ICICI Bank')
    expect(institutionOf('  Kotak  ')).toBe('Kotak Mahindra Bank')
  })
  it('keeps similarly named banks apart', () => {
    expect(institutionOf('Indian Bank')).toBe('Indian Bank')
    expect(institutionOf('Indian Overseas Bank FD')).toBe('Indian Overseas Bank')
    expect(institutionOf('Bank of India')).toBe('Bank of India')
    expect(institutionOf('Bank of Baroda')).toBe('Bank of Baroda')
    expect(institutionOf('Punjab & Sind Bank')).toBe('Punjab & Sind Bank')
    expect(institutionOf('Punjab National Bank')).toBe('Punjab National Bank')
    expect(institutionOf('Kotak Mahindra')).toBe('Kotak Mahindra Bank')
    expect(institutionOf('Mahindra Finance')).toBe('Mahindra Finance')
  })
  it('trims product codes after "Bank" for unknown institutions', () => {
    expect(institutionOf('Northgate Bank Resident RIC')).toBe('Northgate Bank')
    expect(institutionOf('Northgate Bank FD')).toBe('Northgate Bank')
    expect(institutionOf('Crestmark Recurring Deposit')).toBe('Crestmark')
  })
  it('does not strip letters inside an unknown name', () => {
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
    expect(groupByInstitution(rows).map(g => g.label)).toEqual(['State Bank of India', 'HDFC Bank'])
  })

  it('sums to the table totals', () => {
    const g = groupByInstitution(rows)
    expect(g.reduce((a, x) => a + x.invested, 0)).toBe(350000)
    expect(g.reduce((a, x) => a + x.value, 0)).toBe(373000)
  })
})
