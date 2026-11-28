import { describe, it, expect } from 'vitest'
import { attentionItems, depositInsuranceGaps, maturityLadder, DICGC_LIMIT } from './attention.js'

const from = new Date('2026-11-28T00:00:00')
const data = { members: [{ id: 'you', name: 'You' }, { id: 'mom', name: 'Mom' }] }
const fd = (o) => ({ member: 'you', principal: 100000, current_value: 100000, ...o })
const empty = { fixed: [], insurance: [] }

describe('depositInsuranceGaps', () => {
  it('flags a member above the limit at one bank, merging name variants', () => {
    const rows = [
      fd({ name: 'HDFC Bank FD', current_value: 300000 }),
      fd({ name: 'HDFC Bank',    current_value: 250000 }),
    ]
    const g = depositInsuranceGaps(rows, data)
    expect(g).toHaveLength(1)
    expect(g[0]).toMatchObject({ memberName: 'You', bank: 'HDFC Bank', value: 550000, excess: 50000 })
  })

  it('counts each depositor separately', () => {
    const rows = [
      fd({ name: 'SBI', member: 'you', current_value: 300000 }),
      fd({ name: 'SBI', member: 'mom', current_value: 300000 }),
    ]
    expect(depositInsuranceGaps(rows, data)).toEqual([])
  })

  it('treats exactly the limit as covered', () => {
    expect(depositInsuranceGaps([fd({ name: 'SBI', current_value: DICGC_LIMIT })], data)).toEqual([])
  })

  it('falls back to principal when current value is missing', () => {
    const g = depositInsuranceGaps([fd({ name: 'SBI', principal: 600000, current_value: 0 })], data)
    expect(g[0].value).toBe(600000)
  })
})

describe('maturityLadder', () => {
  const rows = [
    fd({ name: 'A', matures: '2026-07-01', current_value: 50000 }),
    fd({ name: 'B', matures: '2027-01-15', current_value: 200000 }),
    fd({ name: 'C', matures: '2027-01-30', current_value: 100000 }),
    fd({ name: 'D', matures: '2026-12-05', current_value: 10000 }),
    fd({ name: 'E', matures: '2029-03-01', current_value: 70000 }),
    fd({ name: 'F', matures: '' }),
  ]

  it('orders matured, then months, then later years', () => {
    expect(maturityLadder(rows, from).map(b => b.label)).toEqual(['Matured', 'Dec 2026', 'Jan 2027', '2029'])
  })

  it('sums value and count per bucket', () => {
    const jan = maturityLadder(rows, from).find(b => b.label === 'Jan 2027')
    expect(jan).toMatchObject({ total: 300000, count: 2, matured: false })
  })

  it('skips deposits without a maturity date', () => {
    expect(maturityLadder(rows, from).reduce((a, b) => a + b.count, 0)).toBe(5)
  })
})

describe('attentionItems', () => {
  it('is empty when nothing needs action', () => {
    expect(attentionItems(data, empty, from)).toEqual([])
  })

  it('lists matured and soon-maturing deposits as separate items', () => {
    const h = { ...empty, fixed: [
      fd({ name: 'Old FD',  matures: '2026-11-01', current_value: 120000 }),
      fd({ name: 'Soon FD', matures: '2026-12-10' }),
      fd({ name: 'Far FD',  matures: '2027-06-01' }),
    ] }
    const items = attentionItems(data, h, from)
    expect(items.map(i => i.key)).toEqual(['fd-matured', 'fd-soon'])
    expect(items[0]).toMatchObject({ tone: 'neg', tab: 'fixed' })
    expect(items[0].detail).toContain('Old FD')
    expect(items[1].detail).toBe('Soon FD (12d)')
  })

  it('includes premiums due within the insurance window', () => {
    const h = { ...empty, insurance: [
      { name: 'Term plan', premium: 24000, freq: 'annual', due_date: '2020-12-05' },
      { name: 'Later',     premium: 10000, freq: 'annual', due_date: '2020-06-01' },
    ] }
    const items = attentionItems(data, h, from)
    expect(items).toHaveLength(1)
    expect(items[0]).toMatchObject({ key: 'premium-due', tab: 'insurance' })
    expect(items[0].detail).toBe('Term plan (7d)')
  })

  it('includes the deposit-insurance check', () => {
    const h = { ...empty, fixed: [fd({ name: 'SBI', matures: '2028-01-01', current_value: 700000 })] }
    const items = attentionItems(data, h, from)
    expect(items.map(i => i.key)).toEqual(['dicgc'])
    expect(items[0].detail).toContain('You at State Bank of India')
  })
})
