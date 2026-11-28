import { useState } from 'react'
import { fmtCompact, fmtDate } from '../../../data/format.js'
import { KICK } from '../../../data/tokens.js'
import { Icon } from '../../../components/Icons.jsx'
import { fundOverlap, shortFund, HIGH_OVERLAP, CLUSTER_OVERLAP, DISTINCT_OVERLAP } from '../overlap.js'

const BASIS_KEY = 'kosh.overlap.basis'
const OPEN_KEY = 'kosh.overlap.open'
const read = (k, fallback) => { try { return localStorage.getItem(k) ?? fallback } catch { return fallback } }
const write = (k, v) => { try { localStorage.setItem(k, v) } catch { /* storage blocked */ } }

const pct = (x, dp = 0) => (x * 100).toFixed(dp) + '%'
const whole = x => Math.round(x * 100)
const TOP_STOCKS = 10, TOP_SECTORS = 8, TOP_SHARED = 8
// Portfolios are monthly; one older than this has missed at least a month.
const STALE_DAYS = 75

// Heatmap bands: under 15% different, 15–30, 30–50, 50%+ largely the same.
function cellColor(p) {
  if (p >= HIGH_OVERLAP) return { bg: 'var(--gold)', fg: '#fff' }
  if (p >= 0.3) return { bg: 'var(--accent)', fg: '#fff' }
  if (p >= DISTINCT_OVERLAP) return { bg: 'color-mix(in srgb, var(--accent) 22%, #fff)', fg: 'var(--accent-ink)' }
  return { bg: 'var(--line-2)', fg: 'var(--ink-2)' }
}
const LEGEND = [[0, 'Under 15% · different'], [0.15, '15–30%'], [0.3, '30–50%'], [0.5, '50%+ · largely the same']]

// Fund overlap, under the mutual fund table. Collapsed to one line that
// still carries the headline (how alike the most similar funds are);
// opened, a matrix of every fund pair, the selected pair's shared stocks,
// what the groupings mean, and the stock / sector look-through. Needs each
// fund's monthly portfolio in data.fund_holdings (/kosh-holdings skill or
// `go run ./cmd/holdings`).
export default function FundOverlap({ data, rows }) {
  const [basis, setBasis] = useState(() => read(BASIS_KEY, 'value') === 'sip' ? 'sip' : 'value')
  const [open, setOpen] = useState(() => read(OPEN_KEY, '0') === '1')
  const [sel, setSel] = useState(null)

  const equityFunds = rows.filter(r => !/debt/i.test(r.category || '')).length
  if (equityFunds < 2) return null

  const anySip = rows.some(r => (r.sip || 0) > 0)
  const b = anySip ? basis : 'value'
  const v = fundOverlap(rows, data.fund_holdings, b)
  const per = b === 'sip' ? '/mo' : ''
  const ready = v.funds.length >= 2

  const toggle = () => setOpen(o => { write(OPEN_KEY, o ? '0' : '1'); return !o })
  const choose = next => { setBasis(next); write(BASIS_KEY, next); setSel(null) }

  // Collapsed headline: the strongest group of alike funds, else reassurance.
  const top = v.pairs[0]
  const lead = v.clusters[0]
  const headline = !ready
    ? (v.funds.length === 0 ? 'Import your funds’ monthly portfolios to compare them' : 'Import one more fund’s portfolio to compare')
    : lead
      ? `${lead.funds.length} funds, ${whole(lead.avg)}% alike · ${shortFund(top.a)} & ${shortFund(top.b)} ${pct(top.overlap)}`
      : 'No funds repeat each other'
  const tone = ready && top && top.overlap >= HIGH_OVERLAP ? 'gold' : 'calm'

  return (
    <section className="ovl" aria-label="Fund overlap">
      <button className={'ovl-toggle ' + tone} onClick={toggle} aria-expanded={open}>
        <span className="ovl-toggle-text">
          <span style={KICK}>Fund overlap</span>
          <span className="ovl-headline">{headline}</span>
        </span>
        <span className="ovl-toggle-cta">
          {open ? 'Hide' : 'View'}
          <span className={'attn-caret' + (open ? ' open' : '')}><Icon name="chevD" size={14} /></span>
        </span>
      </button>

      {open && (ready ? <Panel v={v} b={b} per={per} anySip={anySip} choose={choose} sel={sel} setSel={setSel} /> : (
        <p className="ovl-empty">
          Overlap needs each fund’s monthly portfolio, which AMCs publish as Excel files. On a
          self-hosted Kosh, run <code>/kosh-holdings</code> in Claude Code to fetch and import them.
          {v.missing.length > 0 && <> Missing: {v.missing.map(shortFund).join(', ')}.</>}
        </p>
      ))}
    </section>
  )
}

function Panel({ v, b, per, anySip, choose, sel, setSel }) {
  const pairOf = new Map()
  for (const p of v.pairs) { pairOf.set(p.a + '|' + p.b, p); pairOf.set(p.b + '|' + p.a, p) }
  const P = (x, y) => pairOf.get(x + '|' + y)

  // Order: each alike group together, then the rest by amount.
  const grouped = v.clusters.flatMap(c => c.funds.map(f => f.name))
  const inGroup = new Set(grouped)
  const list = [...grouped, ...v.funds.filter(f => !inGroup.has(f.name)).map(f => f.name)]
  const amountOf = new Map(v.funds.map(f => [f.name, f.amount]))

  const cur = (sel && P(sel[0], sel[1])) || v.pairs[0]
  const stale = v.oldestAsOf && (Date.now() - new Date(v.oldestAsOf)) / 864e5 > STALE_DAYS

  return (
    <div className="ovl-panel">
      <div className="ovl-head">
        <p className="ovl-sub">
          {v.funds.length} funds · {fmtCompact(v.amount)}{per} looked through to their stocks
          {v.oldestAsOf && <> · portfolios as of {fmtDate(v.oldestAsOf)}</>}
          {stale && <span className="ovl-warn"> · due for a refresh</span>}
        </p>
        {anySip && (
          <div className="seg seg-sm" role="group" aria-label="Weigh funds by">
            <button className={b === 'value' ? 'active' : ''} onClick={() => choose('value')}>By value</button>
            <button className={b === 'sip' ? 'active' : ''} onClick={() => choose('sip')}>By monthly SIP</button>
          </div>
        )}
      </div>

      <div className="ov-grid">
        <div style={{ minWidth: 0 }}>
          <div className="ov-scroll">
            <table className="ov-mx" aria-label="Overlap between each pair of funds, in percent">
              <thead>
                <tr>
                  <th />
                  {list.slice(0, -1).map(f => <th key={f} scope="col" className="ov-col" title={f}><span>{shortFund(f)}</span></th>)}
                </tr>
              </thead>
              <tbody>
                {list.slice(1).map((a, ri) => (
                  <tr key={a}>
                    <th scope="row" className="ov-row" title={a}>{shortFund(a)}</th>
                    {list.slice(0, -1).map((bName, ci) => {
                      if (ci > ri) return <td key={bName} />
                      const p = P(a, bName)
                      const c = cellColor(p.overlap)
                      const on = cur && ((cur.a === a && cur.b === bName) || (cur.a === bName && cur.b === a))
                      return (
                        <td key={bName}>
                          <button className={'ov-cell' + (on ? ' on' : '')} style={{ background: c.bg, color: c.fg }}
                            aria-label={`${shortFund(a)} and ${shortFund(bName)}: ${pct(p.overlap)} overlap`} aria-pressed={!!on}
                            onClick={() => setSel([a, bName])}>{whole(p.overlap)}</button>
                        </td>
                      )
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="ov-legend">
            {LEGEND.map(([x, t]) => (
              <span key={x}><span className="ov-swatch" style={{ background: cellColor(x).bg }} />{t}</span>
            ))}
          </div>

          {cur && <PairDetail pair={cur} per={per} />}
        </div>

        <div className="ov-side">
          <div className="ovl-kicker">What this means</div>
          {v.clusters.length === 0 && (
            <div className="ov-card" style={{ background: 'var(--pos-soft)' }}>
              <div className="ov-card-title">No funds repeat each other</div>
              <div className="ov-card-text">No pair shares {pct(CLUSTER_OVERLAP)} or more of its portfolio.</div>
            </div>
          )}
          {v.clusters.map(c => {
            const same = c.max >= HIGH_OVERLAP
            return (
              <div key={c.funds.map(f => f.name).join('|')} className="ov-card" style={{ background: same ? 'var(--gold-soft)' : 'var(--accent-soft)' }}>
                <div className="ov-card-row">
                  <div className="ov-card-title">{c.funds.length} funds, {whole(c.avg)}% alike</div>
                  <div className="num ov-card-amt">{fmtCompact(c.amount)}{per}</div>
                </div>
                <div className="ov-chips">
                  {c.funds.map(f => (
                    <span key={f.name} className="ov-chip">{shortFund(f.name)} <span className="num">{fmtCompact(amountOf.get(f.name) || 0)}</span></span>
                  ))}
                </div>
                <div className="ov-card-text">
                  {same
                    ? <>These hold mostly the same stocks, so {whole(c.amount / v.amount)}% of your {b === 'sip' ? 'monthly SIP' : 'fund money'} is bought more than once. Keeping one would give you nearly the same exposure.</>
                    : <>A big share of their stocks is the same. Check whether each still has a different job in your portfolio.</>}
                </div>
              </div>
            )
          })}
          {v.distinct.length > 0 && (
            <div className="ov-card" style={{ background: 'var(--surface-2)', border: '1px solid var(--line)' }}>
              <div className="ov-card-title">Adds variety</div>
              <div className="ov-chips">
                {v.distinct.map(n => <span key={n} className="ov-chip">{shortFund(n)}</span>)}
              </div>
              <div className="ov-card-text">Shares under {pct(DISTINCT_OVERLAP)} with every other fund you hold.</div>
            </div>
          )}
          <div className="ovl-note">
            Overlap adds up the smaller weight of every stock two funds both hold.
            {v.missing.length > 0 && <> No portfolio yet for {v.missing.map(shortFund).join(', ')}.</>}
            {v.noStocks.length > 0 && <> {v.noStocks.map(shortFund).join(', ')} hold{v.noStocks.length === 1 ? 's' : ''} no stocks.</>}
          </div>
        </div>
      </div>

      <LookThrough v={v} b={b} per={per} />
    </div>
  )
}

function PairDetail({ pair, per }) {
  const rows = pair.shared.slice(0, TOP_SHARED)
  const max = Math.max(1e-9, ...rows.map(r => Math.max(r.a, r.b)))
  const same = pair.overlap >= HIGH_OVERLAP
  return (
    <div className="ov-detail">
      <div className="ov-detail-head">
        <div className="ov-card-title">{shortFund(pair.a)} <span className="ov-and">and</span> {shortFund(pair.b)}</div>
        <div className="num ov-alike" style={{ color: same ? 'var(--gold)' : 'var(--accent)' }}>{pct(pair.overlap)} alike</div>
        <div style={{ flex: 1 }} />
        <div className="cell-sub" style={{ marginTop: 0 }}>
          {pair.common} stock{pair.common !== 1 ? 's' : ''} in common · {fmtCompact(pair.inBoth)}{per} of yours in them
        </div>
      </div>
      {rows.length === 0 ? (
        <div className="cell-sub" style={{ marginTop: 10 }}>These two funds share no stocks.</div>
      ) : (
        <table className="ov-shared">
          <thead><tr>
            <th>Shared stock</th>
            <th><span className="ov-key" style={{ background: 'var(--accent)' }} />{shortFund(pair.a)}</th>
            <th><span className="ov-key" style={{ background: 'var(--ink-3)' }} />{shortFund(pair.b)}</th>
          </tr></thead>
          <tbody>
            {rows.map(r => (
              <tr key={r.isin}>
                <td><div className="ov-stock">{r.name}</div><div className="cell-sub" style={{ marginTop: 1 }}>{r.sector || 'Other'}</div></td>
                <td><div className="ov-bar"><span style={{ width: (r.a / max * 100) + '%', background: 'var(--accent)' }} /></div><span className="num">{pct(r.a, 1)}</span></td>
                <td><div className="ov-bar"><span style={{ width: (r.b / max * 100) + '%', background: 'var(--ink-3)' }} /></div><span className="num">{pct(r.b, 1)}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {pair.shared.length > rows.length && <div className="cell-sub">and {pair.shared.length - rows.length} more</div>}
    </div>
  )
}

// The stock and sector look-through, folded away under the overlap view.
function LookThrough({ v, b, per }) {
  return (
    <details className="ov-look">
      <summary>Biggest stocks and sectors across your funds</summary>
      <div className="ov-look-grid">
        <div className="tbl-scroll">
          <table className="tbl">
            <thead><tr>
              <th>Stock</th>
              <th className="r">Share</th>
              <th className="r">{b === 'sip' ? 'Per month' : 'Amount'}</th>
            </tr></thead>
            <tbody>
              {v.stocks.slice(0, TOP_STOCKS).map(s => (
                <tr key={s.isin}>
                  <td>
                    <div className="cell-strong">{s.name}</div>
                    <div className="cell-sub" title={s.funds.join(', ')}>
                      {s.sector ? s.sector + ' · ' : ''}in {s.funds.length} fund{s.funds.length !== 1 ? 's' : ''}
                    </div>
                  </td>
                  <td className="r num cell-strong">{pct(s.share, 1)}</td>
                  <td className="r num">{fmtCompact(s.amount)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <ul className="ovl-sectors">
          {v.sectors.slice(0, TOP_SECTORS).map(s => (
            <li key={s.sector}>
              <div className="ovl-sector-row">
                <span className="ovl-sector-name">{s.sector}</span>
                <span className="num"><strong>{pct(s.share, 1)}</strong> · {fmtCompact(s.amount)}</span>
              </div>
              <div className="ov-bar ov-bar-full" aria-hidden="true">
                <span style={{ width: pct(Math.min(s.share / (v.sectors[0]?.share || 1), 1), 1), background: 'var(--accent)' }} />
              </div>
            </li>
          ))}
        </ul>
      </div>
      <p className="ovl-note">Shares are of the {fmtCompact(v.amount)}{per} in these funds; the rest is their cash, debt and other holdings.</p>
    </details>
  )
}
