import { pickReturn, fmtReturn } from '../returns.js'

// One holding's return: the annual figure ("/yr"), or the total gain when
// there are no dates or it's under a year old ("total"). Estimated annual
// figures (rebuilt from the SIP schedule) carry a ≈. The title explains.
export default function ReturnCell({ r, afterTax }) {
  const p = pickReturn(r, afterTax)
  if (!p || p.value == null) return <span className="ret-none" title={p?.title}>—</span>
  const tone = p.value > 0 ? 'pos' : p.value < 0 ? 'neg' : ''
  return (
    <span className="ret" title={p.title}>
      <span className={'ret-val num ' + tone}>{p.estimated ? '≈' : ''}{fmtReturn(p.value)}</span>
      <span className="ret-unit">{p.annual ? '/yr' : 'total'}</span>
    </span>
  )
}

// A column for EditableTable.
export const returnColumn = (data, kind, afterTax, returnOf) => ({
  key: '_return',
  label: afterTax ? 'Return after tax' : 'Return',
  align: 'right',
  render: row => <ReturnCell r={returnOf(data, kind, row.id)} afterTax={afterTax} />,
})
