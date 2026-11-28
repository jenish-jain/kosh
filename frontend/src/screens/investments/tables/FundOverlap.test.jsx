import { describe, it, expect, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import FundOverlap from './FundOverlap.jsx'

const H = (isin, name, weight) => ({ isin, name, sector: 'Banks', weight, kind: 'equity' })
const shared = [H('INE1', 'HDFC Bank', 0.3), H('INE2', 'ICICI Bank', 0.3)]

const data = {
  fund_holdings: [
    { fund: 'Alpha Index Fund', as_of: '2026-10-31', holdings: shared },
    { fund: 'Beta Large Cap Fund', as_of: '2026-10-31', holdings: [...shared, H('INE3', 'Axis Bank', 0.1)] },
    { fund: 'Gamma Pharma Fund', as_of: '2026-10-31', holdings: [H('INE9', 'Sun Pharma', 0.5)] },
  ],
}
const rows = [
  { name: 'Alpha Index Fund', current: 300000, sip: 10000, category: 'Equity' },
  { name: 'Beta Large Cap Fund', current: 100000, sip: 0, category: 'Equity' },
  { name: 'Gamma Pharma Fund', current: 50000, sip: 0, category: 'Equity' },
]

describe('FundOverlap', () => {
  beforeEach(() => localStorage.clear())

  it('starts collapsed, with the headline still visible', () => {
    render(<FundOverlap data={data} rows={rows} />)
    expect(screen.getByRole('button', { name: /fund overlap/i })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.getByText(/2 funds, 60% alike · Alpha Index & Beta Large Cap 60%/)).toBeInTheDocument()
    expect(screen.queryByText('What this means')).not.toBeInTheDocument()
  })

  it('opens to the matrix, the alike group and the pair detail, and remembers it', () => {
    render(<FundOverlap data={data} rows={rows} />)
    fireEvent.click(screen.getByRole('button', { name: /fund overlap/i }))
    expect(screen.getByText('What this means')).toBeInTheDocument()
    expect(screen.getByText('2 funds, 60% alike')).toBeInTheDocument()
    expect(screen.getByText(/bought more than once/)).toBeInTheDocument()
    expect(screen.getByText('Adds variety')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Beta Large Cap and Alpha Index: 60% overlap' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByText('60% alike')).toBeInTheDocument()
    expect(localStorage.getItem('kosh.overlap.open')).toBe('1')
  })

  it('switches the detail to the clicked pair', () => {
    localStorage.setItem('kosh.overlap.open', '1')
    render(<FundOverlap data={data} rows={rows} />)
    fireEvent.click(screen.getByRole('button', { name: 'Gamma Pharma and Alpha Index: 0% overlap' }))
    expect(screen.getByText('These two funds share no stocks.')).toBeInTheDocument()
  })

  it('stays out of the way with fewer than two equity funds', () => {
    const { container } = render(<FundOverlap data={data} rows={rows.slice(0, 1)} />)
    expect(container).toBeEmptyDOMElement()
  })
})
