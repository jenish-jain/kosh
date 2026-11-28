import { describe, it, expect, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import NetWorthTrend from './NetWorthTrend.jsx'

const old = (month, value) => ({ month, value })
const row = (month, mf, fixed, invested) => ({ month, mf, fixed, invested, loans: 0, value: mf + fixed })

describe('NetWorthTrend', () => {
  beforeEach(() => localStorage.clear())

  it('splits the change into money put in and growth', () => {
    render(<NetWorthTrend history={[row('Jan 26', 100000, 50000, 120000), row('Feb 26', 130000, 50000, 140000)]} />)
    expect(screen.getByText('+₹30K')).toBeInTheDocument()
    expect(screen.getByText(/\+₹20K put in · \+₹10K market growth/)).toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Breakdown, Feb 26' })).toBeInTheDocument()
  })

  it('waits for two split months before drawing the split', () => {
    render(<NetWorthTrend history={[old('Jan 26', 100000), row('Feb 26', 90000, 20000, 100000)]} />)
    expect(screen.getByText(/starts from Feb 26 and appears once a second month/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'By class' })).not.toBeInTheDocument()
    expect(screen.queryByText(/put in/)).not.toBeInTheDocument()
  })

  it('draws loans below zero and explains the line', () => {
    const r = (m, mf, loans) => ({ month: m, mf, invested: mf, loans, value: mf - loans })
    render(<NetWorthTrend history={[r('Jan 26', 100000, 40000), r('Feb 26', 110000, 38000)]} />)
    expect(screen.getByText(/the band below is what it owes/)).toBeInTheDocument()
    expect(screen.getByText('Loans (below 0)')).toBeInTheDocument()
  })

  it('shows one point per month', () => {
    render(<NetWorthTrend history={[old('Jan 26', 100), old('Feb 26', 50), old('Feb 26', 200)]} />)
    expect(screen.getByText(/since Jan 26/)).toBeInTheDocument()
    expect(screen.getByText('+₹100')).toBeInTheDocument()
  })

  it('remembers the range and says when it ignores the member filter', () => {
    const h = Array.from({ length: 15 }, (_, i) => old('m' + i, 1000 + i))
    render(<NetWorthTrend history={h} memberScoped />)
    expect(screen.getByText(/whole family/i)).toBeInTheDocument()
    expect(screen.getByText(/since m2$/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '6M' }))
    expect(screen.getByText(/since m8$/)).toBeInTheDocument()
    expect(localStorage.getItem('kosh.trend.range')).toBe('6M')
  })

  it('needs two months', () => {
    const { container } = render(<NetWorthTrend history={[old('Jan 26', 1)]} />)
    expect(container).toBeEmptyDOMElement()
  })
})
