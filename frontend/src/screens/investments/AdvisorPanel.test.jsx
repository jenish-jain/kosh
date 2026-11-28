import { describe, it, expect, beforeEach, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'

const update = vi.fn(() => Promise.resolve())
vi.mock('../../data/context.jsx', () => ({ useData: () => ({ update, reload: vi.fn() }) }))
import AdvisorPanel, { latestRun } from './AdvisorPanel.jsx'

const rec = (id, date, extra = {}) => ({ id, generated_date: date, category: 'Matured deposit', headline: 'Reinvest ' + id, rationale: 'Because.', status: 'new', superseded_by: '', amount: 50000, ...extra })

describe('AdvisorPanel', () => {
  beforeEach(() => { localStorage.clear(); update.mockClear() })

  it('shows only the latest run', () => {
    expect(latestRun([rec('a', '2026-10-01'), rec('b', '2026-11-28'), rec('c', '2026-11-28')]).map(r => r.id)).toEqual(['b', 'c'])
    expect(latestRun(undefined)).toEqual([])
  })

  it('collapses to the top open suggestion', () => {
    render(<AdvisorPanel data={{ invest_recommendations: [rec('x', '2026-11-28'), rec('y', '2026-11-28', { status: 'dismissed' })] }} />)
    expect(screen.getByText('1 open · Reinvest x')).toBeInTheDocument()
    expect(screen.queryByText('Because.')).not.toBeInTheDocument()
  })

  it('invites a first review when there are none', () => {
    render(<AdvisorPanel data={{}} />)
    expect(screen.getByText(/Get an AI review/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /suggestions/i }))
    expect(screen.getByRole('button', { name: /Review my investments/ })).toBeInTheDocument()
    expect(screen.getByText(/Educational, not investment advice/)).toBeInTheDocument()
  })

  it('marks a suggestion done', () => {
    localStorage.setItem('kosh.advisor.open', '1')
    render(<AdvisorPanel data={{ invest_recommendations: [rec('x', '2026-11-28', { from: 'Old FD', to: 'a liquid fund', risks: 'Check timing.' })] }} />)
    expect(screen.getByText('Old FD')).toBeInTheDocument()
    expect(screen.getByText(/Check timing/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /Done/ }))
    expect(update).toHaveBeenCalledWith('InvestRecommendations', 'x', { status: 'actioned' })
  })
})
