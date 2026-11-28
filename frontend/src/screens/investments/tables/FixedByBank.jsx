import { fmtINR } from '../../../data/format.js'
import { KICK } from '../../../data/tokens.js'
import { groupByInstitution } from '../fixedByBank.js'

// Per-bank roll-up of deposits, so the totals can be checked against what
// each bank's app shows. Hidden when everything sits with one bank — the
// TotalsBar above already says the same thing.
export default function FixedByBank({ rows, gaps = [] }) {
  const groups = groupByInstitution(rows)
  if (groups.length < 2) return null
  // DICGC cover is per depositor per bank, so a bank row is flagged when any
  // one member's deposits there exceed it (the row total itself may not).
  const overCover = new Set(gaps.map(g => g.bank.toLowerCase().replace(/\s+/g, ' ')))

  return (
    <div style={{ marginTop: 28 }}>
      <div style={{ ...KICK, marginBottom: 10 }}>By institution</div>
      <div className="tbl-scroll">
        <table className="tbl">
          <thead><tr>
            <th>Bank / Institution</th>
            <th className="r">Invested</th>
            <th className="r">Value today</th>
            <th className="r">Earned</th>
          </tr></thead>
          <tbody>
            {groups.map(g => (
              <tr key={g.key}>
                <td>
                  <div className="cell-strong">{g.label}</div>
                  <div className="cell-sub">
                    {g.count} deposit{g.count !== 1 ? 's' : ''}
                    {g.matured > 0 && (
                      <span style={{ color: 'var(--neg)', fontWeight: 600 }}> · {g.matured} matured</span>
                    )}
                    {overCover.has(g.key) && (
                      <span style={{ color: 'var(--warn)', fontWeight: 600 }} title="One depositor here holds more than the ₹5L DICGC insurance cover">
                        {' '}· above ₹5L cover
                      </span>
                    )}
                  </div>
                </td>
                <td className="r num">{fmtINR(g.invested)}</td>
                <td className="r num cell-strong">{fmtINR(g.value)}</td>
                <td className="r num" style={{ color: g.earned > 0 ? 'var(--pos)' : g.earned < 0 ? 'var(--neg)' : undefined }}>
                  {g.earned > 0 ? '+' : ''}{fmtINR(g.earned)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
