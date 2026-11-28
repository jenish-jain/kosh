import { describe, it, expect } from 'vitest'
import { pickReturn, returnOf, classReturnOf, fmtReturn } from './returns.js'

const data = {
  returns: [
    { kind: 'mf', id: 'a', annual: 0.14, annual_after_tax: 0.12, simple: 0.3, simple_after_tax: 0.26, years: 2, basis: 'dated' },
    { kind: 'mf', id: 'b', simple: 0.08, simple_after_tax: 0.07, years: 0.5, basis: 'estimated' },
    { kind: 'stocks', id: 's', simple: 0.2, years: 0, basis: 'simple', note: 'No purchase dates.' },
    { kind: 'mf', id: 'c', annual: 0.1, annual_after_tax: 0.09, simple: 0.1, years: 1.2, basis: 'estimated' },
  ],
  class_returns: [{ kind: 'mf', member: '', annual: 0.13 }, { kind: 'mf', member: 'you', annual: 0.15 }],
}

describe('returns', () => {
  it('prefers the annual figure, before or after tax', () => {
    expect(pickReturn(returnOf(data, 'mf', 'a'), false)).toMatchObject({ value: 0.14, annual: true, estimated: false })
    expect(pickReturn(returnOf(data, 'mf', 'a'), true)).toMatchObject({ value: 0.12, annual: true })
  })
  it('falls back to the total return when under a year or undated', () => {
    const p = pickReturn(returnOf(data, 'mf', 'b'), false)
    expect(p).toMatchObject({ value: 0.08, annual: false })
    expect(p.title).toMatch(/Under a year/)
  })
  it('marks estimated annual figures', () => {
    expect(pickReturn(returnOf(data, 'mf', 'c'), false).estimated).toBe(true)
  })
  it('says when tax isn’t estimated', () => {
    const p = pickReturn(returnOf(data, 'stocks', 's'), true)
    expect(p.value).toBeNull()
    expect(p.title).toMatch(/No purchase dates/)
  })
  it('finds class returns by member, family by default', () => {
    expect(classReturnOf(data, 'mf').annual).toBe(0.13)
    expect(classReturnOf(data, 'mf', 'you').annual).toBe(0.15)
    expect(classReturnOf(data, 'fixed')).toBeNull()
  })
  it('formats with a sign', () => {
    expect(fmtReturn(0.1234)).toBe('+12.3%')
    expect(fmtReturn(-0.05)).toBe('−5.0%')
  })
})
