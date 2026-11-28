// Returns are computed by the backend (models.ComputeReturns) and served as
// data.returns (one per holding) and data.class_returns (each class's
// combined return per member, member "" = whole family). These helpers
// look them up and pick the figure to show.

export function returnOf(data, kind, id) {
  return (data.returns || []).find(r => r.kind === kind && r.id === id) || null
}

export function classReturnOf(data, kind, memberId) {
  return (data.class_returns || []).find(c => c.kind === kind && c.member === (memberId || '')) || null
}

// pickReturn(r, afterTax) → what a cell shows:
//   { value, annual, estimated, title }
// value is the annual return when there is one, else the total (simple)
// return; annual says which. null when there's nothing to show.
export function pickReturn(r, afterTax) {
  if (!r) return null
  const annual = afterTax ? r.annual_after_tax : r.annual
  if (annual != null) {
    return { value: annual, annual: true, estimated: r.basis === 'estimated', title: titleFor(r, afterTax, true) }
  }
  const simple = afterTax ? r.simple_after_tax : r.simple
  if (simple == null) return afterTax ? { value: null, annual: false, estimated: false, title: 'Tax on this isn’t estimated. ' + (r.note || '') } : null
  return { value: simple, annual: false, estimated: false, title: titleFor(r, afterTax, false) }
}

function titleFor(r, afterTax, annual) {
  const what = annual
    ? `Annual return${afterTax ? ' after the tax due if sold today' : ''}, from when the money went in.`
    : `Total return since buying${afterTax ? ', after the tax due if sold today' : ''}.${r.years > 0 && r.years < 1 ? ' Under a year old, so not annualised.' : ''}`
  return [what, r.note].filter(Boolean).join(' ')
}

export const fmtReturn = v => (v >= 0 ? '+' : '−') + Math.abs(v * 100).toFixed(1) + '%'
