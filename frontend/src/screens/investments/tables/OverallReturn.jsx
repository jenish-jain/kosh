import { KICK, SERIF } from '../../../data/tokens.js'
import { fmtReturn } from '../returns.js'

// A class's combined annual return, for its totals bar. Nothing when there
// isn't one (under a year of history, or no dated holdings).
export default function OverallReturn({ c, afterTax }) {
  const v = afterTax ? c?.annual_after_tax : c?.annual
  if (v == null) return null
  return (
    <div style={{ textAlign: 'right' }} title="Combined annual return across these holdings, from when the money went in">
      <div style={KICK}>{afterTax ? 'Overall after tax' : 'Overall return'}</div>
      <div className="num" style={{ fontFamily: SERIF, fontWeight: 500, fontSize: 19, marginTop: 2, color: v >= 0 ? 'var(--pos)' : 'var(--neg)' }}>
        {fmtReturn(v)}<span style={{ fontSize: 12, color: 'var(--ink-3)', fontFamily: 'inherit', fontWeight: 600 }}>/yr</span>
      </div>
    </div>
  )
}
