import { useState } from 'react'
import { fmtCompact, fmtDate } from '../../../data/format.js'
import { KICK } from '../../../data/tokens.js'
import { fundOverlap, shortFund, HIGH_OVERLAP } from '../overlap.js'

const STORE_KEY = 'kosh.overlap.basis'
const readBasis = () => { try { return localStorage.getItem(STORE_KEY) === 'sip' ? 'sip' : 'value' } catch { return 'value' } }
const writeBasis = v => { try { localStorage.setItem(STORE_KEY, v) } catch { /* storage blocked */ } }

const pct = (x, dp = 1) => (x * 100).toFixed(dp) + '%'
const TOP_PAIRS = 5, TOP_STOCKS = 10, TOP_SECTORS = 8
// Portfolios are monthly; one older than this has missed at least a month.
const STALE_DAYS = 75

// Fund overlap, under the mutual fund table: which pairs of funds hold the
// same stocks, and what the family actually owns once every fund is looked
// through to its stocks and sectors. Needs each fund's monthly portfolio in
// data.fund_holdings (the /kosh-holdings skill or `go run ./cmd/holdings`).
export default function FundOverlap({ data, rows }) {
  const [basis, setBasis] = useState(readBasis)
  const anySip = rows.some(r => (r.sip || 0) > 0)
  const b = anySip ? basis : 'value'
  const v = fundOverlap(rows, data.fund_holdings, b)

  const equityFunds = rows.filter(r => !/debt/i.test(r.category || '')).length
  if (equityFunds < 2) return null

  const choose = next => { setBasis(next); writeBasis(next) }
  const stale = v.oldestAsOf && (Date.now() - new Date(v.oldestAsOf)) / 864e5 > STALE_DAYS

  return (
    <section className="ovl" aria-label="Fund overlap">
      <div className="ovl-head">
        <div style={KICK}>Fund overlap</div>
        {anySip && v.funds.length > 0 && (
          <div className="seg seg-sm" role="group" aria-label="Weigh funds by">
            <button className={b === 'value' ? 'active' : ''} onClick={() => choose('value')}>By value</button>
            <button className={b === 'sip' ? 'active' : ''} onClick={() => choose('sip')}>By monthly SIP</button>
          </div>
        )}
      </div>

      {v.funds.length < 2 ? (
        <p className="ovl-empty">
          {v.funds.length === 0
            ? 'Overlap needs each fund’s monthly portfolio, which AMCs publish as Excel files. '
            : 'Only one fund has a portfolio so far — add another to compare. '}
          On a self-hosted Kosh, run <code>/kosh-holdings</code> in Claude Code to fetch and import them.
        </p>
      ) : (
        <>
          <p className="ovl-sub">
            {v.funds.length} funds · {fmtCompact(v.amount)}{b === 'sip' ? ' a month' : ''} looked through to their stocks
            {v.oldestAsOf && <> · portfolios as of {fmtDate(v.oldestAsOf)}</>}
            {stale && <span className="ovl-warn"> · due for a refresh</span>}
          </p>

          <div className="ovl-block">
            <div className="ovl-title">Funds holding the same stocks</div>
            <ul className="ovl-pairs">
              {v.pairs.slice(0, TOP_PAIRS).map(p => {
                const high = p.overlap >= HIGH_OVERLAP
                return (
                  <li key={p.a + '|' + p.b}>
                    <div className="ovl-pair-names">
                      <span>{shortFund(p.a)}</span>
                      <span className="ovl-amp">&amp;</span>
                      <span>{shortFund(p.b)}</span>
                    </div>
                    <div className="ovl-bar" aria-hidden="true">
                      <span className={high ? 'high' : ''} style={{ width: pct(Math.min(p.overlap, 1)) }} />
                    </div>
                    <div className="ovl-pair-num">
                      <strong className={high ? 'ovl-warn' : ''}>{pct(p.overlap, 0)}</strong>
                      <span>{p.common} stock{p.common !== 1 ? 's' : ''} in common</span>
                    </div>
                  </li>
                )
              })}
              {v.pairs.length === 0 && <li className="ovl-none">No two funds share a stock.</li>}
            </ul>
            <p className="ovl-note">
              Overlap adds up the smaller weight of every stock two funds both hold.
              {' '}{pct(HIGH_OVERLAP, 0)} or more means they’re largely the same portfolio.
            </p>
          </div>

          <div className="ovl-grid">
            <div className="ovl-block">
              <div className="ovl-title">Biggest stocks across your funds</div>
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
                        <td className="r num cell-strong">{pct(s.share)}</td>
                        <td className="r num">{fmtCompact(s.amount)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            <div className="ovl-block">
              <div className="ovl-title">By sector</div>
              <ul className="ovl-sectors">
                {v.sectors.slice(0, TOP_SECTORS).map(s => (
                  <li key={s.sector}>
                    <div className="ovl-sector-row">
                      <span className="ovl-sector-name">{s.sector}</span>
                      <span className="num"><strong>{pct(s.share)}</strong> · {fmtCompact(s.amount)}</span>
                    </div>
                    <div className="ovl-bar" aria-hidden="true">
                      <span style={{ width: pct(Math.min(s.share / (v.sectors[0]?.share || 1), 1)) }} />
                    </div>
                  </li>
                ))}
              </ul>
            </div>
          </div>

          <p className="ovl-note">
            Shares are of the {fmtCompact(v.amount)}{b === 'sip' ? ' a month' : ''} in these funds; the rest is their cash, debt and other holdings.
            {v.missing.length > 0 && <> No portfolio yet for {v.missing.map(shortFund).join(', ')}.</>}
            {v.noStocks.length > 0 && <> {v.noStocks.map(shortFund).join(', ')} hold{v.noStocks.length === 1 ? 's' : ''} no stocks.</>}
          </p>
        </>
      )}
    </section>
  )
}
