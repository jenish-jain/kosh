import { Icon } from '../../components/Icons.jsx'
import { KICK } from '../../data/tokens.js'
import { holdingsFor } from '../../data/aggregate.js'
import { attentionItems } from './attention.js'

// Action list above the holdings tabs: what needs doing now (matured FDs,
// upcoming maturities and premiums, deposits above the insured limit).
// Each item jumps to the tab where it can be acted on. Renders nothing when
// there's nothing to do, so a tidy portfolio stays quiet.
export default function AttentionStrip({ data, memberId, setTab }) {
  const items = attentionItems(data, holdingsFor(data, memberId))
  if (!items.length) return null

  return (
    <section className="attn" aria-label="Needs attention">
      <div style={{ ...KICK, marginBottom: 8 }}>Needs attention</div>
      <ul className="attn-list">
        {items.map(it => (
          <li key={it.key}>
            <button className={'attn-item ' + it.tone} onClick={() => setTab(it.tab)}>
              <span className="attn-mark" aria-hidden="true">{it.tone === 'neg' ? '!' : '•'}</span>
              <span className="attn-body">
                <span className="attn-title">{it.title}</span>
                <span className="attn-detail">{it.detail}</span>
              </span>
              <Icon name="chev" size={14} />
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}
