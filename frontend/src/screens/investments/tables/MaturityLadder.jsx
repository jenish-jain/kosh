import { fmtINR, fmtCompact } from '../../../data/format.js'
import { KICK } from '../../../data/tokens.js'
import { maturityLadder } from '../attention.js'

// When deposit money frees up: one bar per month for the next year (later
// maturities grouped by year), so clusters that all mature at once stand out.
// Single series, so no legend; the matured bucket is labelled, not just coloured.
export default function MaturityLadder({ rows }) {
  const buckets = maturityLadder(rows)
  if (buckets.length < 2) return null
  const max = Math.max(...buckets.map(b => b.total)) || 1

  return (
    <div style={{ marginTop: 28 }}>
      <div style={{ ...KICK, marginBottom: 4 }}>Maturity ladder</div>
      <div style={{ fontSize: 12, color: 'var(--ink-3)', marginBottom: 12 }}>
        Value today of deposits maturing in each period
      </div>
      <ul className="ladder">
        {buckets.map(b => (
          <li key={b.key} className={b.matured ? 'matured' : undefined}
            title={`${b.label}: ${b.count} deposit${b.count !== 1 ? 's' : ''}, ${fmtINR(b.total)}`}>
            <span className="ladder-label">{b.label}</span>
            <span className="ladder-track">
              <span className="ladder-bar" style={{ width: `${Math.max(2, (b.total / max) * 100)}%` }} />
            </span>
            <span className="ladder-value num">{fmtCompact(b.total)}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}
