import { useState } from 'react'
import { fmtCompact } from '../../data/format.js'
import { KICK } from '../../data/tokens.js'
import { Icon } from '../../components/Icons.jsx'
import { useData } from '../../data/context.jsx'
import { generateInvestRecommendations } from '../../data/api.js'

const OPEN_KEY = 'kosh.advisor.open'
const readOpen = () => { try { return localStorage.getItem(OPEN_KEY) === '1' } catch { return false } }
const writeOpen = v => { try { localStorage.setItem(OPEN_KEY, v ? '1' : '0') } catch { /* storage blocked */ } }

const TONE = {
  'Matured deposit': 'neg', 'Upcoming maturity': 'warn', 'Overlapping funds': 'warn',
  'Lagging fund': 'warn', 'Tax-efficient switch': 'accent', 'Idle cash': 'accent', General: 'neutral',
}

// The latest run's suggestions, newest first. Older runs are history: the
// advisor already followed up on them when it made the latest one.
export function latestRun(recs) {
  const all = recs || []
  const latest = all.reduce((m, r) => (r.generated_date || '') > m ? r.generated_date : m, '')
  return all.filter(r => r.generated_date === latest && latest)
}

// AI review of the household's investments, on the Investments screen.
// Collapsed to a line with the top open suggestion; opened, each suggestion
// with its from → to, amount, reasoning and risks, to mark done or dismiss.
export default function AdvisorPanel({ data }) {
  const { update, reload } = useData()
  const [open, setOpen] = useState(readOpen)
  const [busy, setBusy] = useState(false)
  const [updating, setUpdating] = useState(null)
  const [error, setError] = useState(null)
  const [note, setNote] = useState(null)

  const recs = latestRun(data.invest_recommendations)
  const openRecs = recs.filter(r => r.status === 'new' && !r.superseded_by)
  const when = recs[0]?.generated_date

  const toggle = () => setOpen(o => { writeOpen(!o); return !o })
  const generate = async () => {
    setBusy(true); setError(null); setNote(null)
    try {
      const res = await generateInvestRecommendations()
      if (res?.note) setNote(res.note)
      else await reload()
    } catch (e) {
      setError(e.message || 'Couldn’t get suggestions.')
    } finally {
      setBusy(false)
    }
  }
  const setStatus = async (id, status) => {
    setUpdating(id)
    try { await update('InvestRecommendations', id, { status }) } finally { setUpdating(null) }
  }

  const headline = recs.length === 0
    ? 'Get an AI review of your funds, deposits and gold'
    : openRecs.length === 0
      ? `Nothing open · last reviewed ${when}`
      : `${openRecs.length} open · ${openRecs[0].headline}`

  return (
    <section className="adv" aria-label="Investment suggestions">
      <button className={'ovl-toggle' + (openRecs.length ? ' adv-has' : '')} onClick={toggle} aria-expanded={open}>
        <span className="ovl-toggle-text">
          <span style={KICK}>Suggestions</span>
          <span className="ovl-headline">{headline}</span>
        </span>
        <span className="ovl-toggle-cta">
          {open ? 'Hide' : 'View'}
          <span className={'attn-caret' + (open ? ' open' : '')}><Icon name="chevD" size={14} /></span>
        </span>
      </button>

      {open && (
        <div className="adv-panel">
          <div className="adv-head">
            <p className="ovl-sub">
              {when ? <>Reviewed {when} · regenerating follows up on these</> : 'Reads your holdings, returns, maturities and fund overlap, and suggests what to look at.'}
            </p>
            <button className="btn primary sm" onClick={generate} disabled={busy}>
              <Icon name="refresh" size={14} /> {busy ? 'Reviewing…' : recs.length ? 'Review again' : 'Review my investments'}
            </button>
          </div>

          {error && <div className="adv-msg neg">{error}</div>}
          {note && <div className="adv-msg">{note}</div>}

          {recs.map(r => {
            const superseded = !!r.superseded_by
            const status = superseded ? 'superseded' : r.status
            return (
              <article key={r.id} className={'adv-card' + (status !== 'new' ? ' done' : '')}>
                <div className="adv-card-top">
                  <span className={'pill ' + (TONE[r.category] || 'neutral')}>{r.category}</span>
                  {status !== 'new' && <span className="pill neutral">{status === 'actioned' ? 'Done' : status === 'dismissed' ? 'Dismissed' : 'Replaced'}</span>}
                  {r.amount > 0 && <span className="num adv-amt">{fmtCompact(r.amount)}</span>}
                </div>
                <h3 className="adv-title">{r.headline}</h3>
                {(r.from || r.to) && (
                  <div className="adv-flow">
                    {r.from && <span className="adv-box">{r.from}</span>}
                    {r.from && r.to && <span aria-hidden="true">→</span>}
                    {r.to && <span className="adv-box">{r.to}</span>}
                  </div>
                )}
                <p className="adv-text">{r.rationale}</p>
                {r.risks && <p className="adv-risk"><strong>Check first:</strong> {r.risks}</p>}
                <div className="adv-foot">
                  {r.facts_used && <span className="adv-facts">Based on: {r.facts_used}</span>}
                  {status === 'new' && (
                    <span className="adv-actions">
                      <button className="btn ghost sm" disabled={updating === r.id} onClick={() => setStatus(r.id, 'actioned')}><Icon name="check" size={14} /> Done</button>
                      <button className="btn ghost sm" disabled={updating === r.id} onClick={() => setStatus(r.id, 'dismissed')}><Icon name="x" size={14} /> Dismiss</button>
                    </span>
                  )}
                </div>
              </article>
            )
          })}

          <p className="ovl-note">
            Educational, not investment advice. Figures come from your own data; the AI only ranks and explains them, and never names a stock or new fund to buy. Check with a SEBI-registered adviser before acting on anything large.
          </p>
        </div>
      )}
    </section>
  )
}
