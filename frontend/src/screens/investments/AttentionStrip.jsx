import { useState } from 'react'
import { Icon } from '../../components/Icons.jsx'

const STORE_KEY = 'kosh.attention.open'
const readOpen = () => { try { return localStorage.getItem(STORE_KEY) === '1' } catch { return false } }
const writeOpen = v => { try { localStorage.setItem(STORE_KEY, v ? '1' : '0') } catch { /* storage blocked */ } }

// Action list above the holdings tabs: what needs doing now (matured FDs,
// upcoming maturities and premiums, deposits above the insured limit).
// Collapsed by default to a single line so it doesn't push the holdings down;
// the tabs also carry a dot for the same items. Expanded, each item jumps to
// the tab where it can be acted on. Renders nothing when there's nothing to do.
export default function AttentionStrip({ items, setTab }) {
  const [open, setOpen] = useState(readOpen)
  if (!items.length) return null

  const tone = items.some(i => i.tone === 'neg') ? 'neg' : 'warn'
  const toggle = () => { setOpen(o => { writeOpen(!o); return !o }) }

  return (
    <section className="attn" aria-label="Needs attention">
      <button className={'attn-summary ' + tone} onClick={toggle} aria-expanded={open}>
        <span className="attn-mark" aria-hidden="true">!</span>
        <span className="attn-summary-text">
          <strong>{items.length} need{items.length === 1 ? 's' : ''} attention</strong>
          <span className="attn-summary-items">{items.map(i => i.short).join(' · ')}</span>
        </span>
        <span className={'attn-caret' + (open ? ' open' : '')}><Icon name="chevD" size={14} /></span>
      </button>

      {open && (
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
      )}
    </section>
  )
}
