import { useEffect, useRef, useState } from 'react'
import { fmtCompact } from '../data/format.js'
import { ED_COL, ED_LABEL } from '../data/constants.js'
import { KICK } from '../data/tokens.js'
import { CLASSES, RANGES, inRange, change, hasBreakdown, assetsOf } from '../data/trend.js'

const RANGE_KEY = 'kosh.trend.range'
const MODE_KEY = 'kosh.trend.mode'
const read = (k, ok, fallback) => { try { const v = localStorage.getItem(k); return ok.includes(v) ? v : fallback } catch { return fallback } }
const write = (k, v) => { try { localStorage.setItem(k, v) } catch { /* storage blocked */ } }

// Loans, drawn below zero.
const LOANS = 'color-mix(in srgb, var(--neg) 45%, var(--surface))'
const signed = v => (v >= 0 ? '+' : '−') + fmtCompact(Math.abs(v))

// Net worth over time, on the Dashboard. "By class" stacks what each asset
// class was worth (the top of the stack is gross assets; the line is net
// worth after loans); "Total" is the net-worth line alone. The headline
// splits the change into money put in and market growth once both ends
// of the range have a breakdown. History is household-wide, so it ignores
// the member filter and says so.
export default function NetWorthTrend({ history, memberScoped }) {
  const [range, setRange] = useState(() => read(RANGE_KEY, Object.keys(RANGES), '1Y'))
  const [mode, setMode] = useState(() => read(MODE_KEY, ['class', 'total'], 'class'))
  const [hover, setHover] = useState(null)
  const ref = useRef(null)
  const [w, setW] = useState(640)
  useEffect(() => {
    if (!ref.current || typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(es => setW(es[0].contentRect.width))
    ro.observe(ref.current)
    return () => ro.disconnect()
  }, [])

  const rows = inRange(history, range)
  if (rows.length < 2) return null
  const c = change(rows)
  // The class split needs two months that have it; until then (and in
  // Total mode) the chart is the net-worth line alone. Total-only months
  // are left out of the split rather than drawn as a different series.
  const split = rows.filter(hasBreakdown)
  const canSplit = split.length >= 2
  const byClass = mode === 'class' && canSplit
  const pts = byClass ? split : rows
  const latest = pts[pts.length - 1]

  // Geometry. Stacked: what's owned stacks up from 0, loans hang below it,
  // and the net-worth line (owned − owed) sits between. Line alone: the
  // axis hugs the data.
  const H = 200, pad = { l: 44, r: 10, t: 10, b: 24 }
  const iw = Math.max(w - pad.l - pad.r, 40), ih = H - pad.t - pad.b
  const vals = pts.map(r => r.value)
  const loans = byClass ? Math.max(0, ...pts.map(r => r.loans || 0)) : 0
  const max = (byClass ? Math.max(...pts.map(assetsOf), ...vals) : Math.max(...vals)) * 1.04
  const min = byClass ? -loans * 1.04 : Math.min(...vals) * 0.97
  const x = i => pad.l + (i / (pts.length - 1)) * iw
  const y = v => pad.t + ih - ((v - min) / (max - min || 1)) * ih
  const ticks = byClass && loans > 0 ? [min, 0, max] : [min, min + (max - min) / 2, max]
  // Month labels every `step` months, roughly 70px apart, always the last
  // one, and never one crowding it.
  const step = Math.max(1, Math.ceil(pts.length / Math.max(2, Math.floor(iw / 70))))
  const last = pts.length - 1
  const showTick = i => i === last || (i % step === 0 && last - i >= step * 0.75)

  // Stacked bands, bottom-up in ED order, then loans below zero.
  const bands = []
  if (byClass) {
    const base = pts.map(() => 0)
    for (const k of CLASSES) {
      if (!pts.some(r => (r[k] || 0) > 0)) continue
      const lo = base.slice()
      pts.forEach((r, i) => { base[i] += r[k] || 0 })
      bands.push({ k, d: area(pts, i => lo[i], i => base[i], x, y) })
    }
    if (loans > 0) bands.push({ k: 'loans', d: area(pts, i => -(pts[i].loans || 0), () => 0, x, y) })
  }
  const line = pts.map((r, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(r.value).toFixed(1)}`).join(' ')
  const pendingSplit = mode === 'class' && !canSplit && split.length === 1

  const onMove = e => {
    const box = e.currentTarget.getBoundingClientRect()
    const px = (e.clientX - box.left) * (w / box.width)
    setHover(Math.max(0, Math.min(pts.length - 1, Math.round(((px - pad.l) / iw) * (pts.length - 1)))))
  }
  const hv = hover != null ? pts[hover] : null
  const legendRow = hv && hasBreakdown(hv) ? hv : (hasBreakdown(latest) ? latest : null)

  const pick = (k, v, set) => { set(v); write(k, v) }

  return (
    <section className="nwt" aria-label="Net worth over time">
      <div className="nwt-head">
        <div style={{ minWidth: 0 }}>
          <div style={KICK}>Net worth over time{memberScoped ? ' · whole family' : ''}</div>
          <div className="nwt-change">
            <strong className={c.total >= 0 ? 'pos' : 'neg'}>{signed(c.total)}</strong>
            {c.pct != null && <span> ({c.pct >= 0 ? '+' : ''}{(c.pct * 100).toFixed(1)}%)</span>}
            <span className="nwt-since"> since {rows[0].month}</span>
          </div>
          {c.putIn != null && (
            <div className="nwt-split">
              {signed(c.putIn)} put in · {signed(c.growth)} market growth
              {Math.abs(c.loanPaid) >= 1 && <> · {signed(c.loanPaid)} {c.loanPaid >= 0 ? 'loans paid down' : 'new loans'}</>}
            </div>
          )}
        </div>
        <div className="nwt-controls">
          <div className="seg seg-sm" role="group" aria-label="Range">
            {Object.keys(RANGES).map(k => (
              <button key={k} className={range === k ? 'active' : ''} onClick={() => pick(RANGE_KEY, k, setRange)}>{k}</button>
            ))}
          </div>
          {canSplit && (
            <div className="seg seg-sm" role="group" aria-label="Show">
              <button className={mode === 'class' ? 'active' : ''} onClick={() => pick(MODE_KEY, 'class', setMode)}>By class</button>
              <button className={mode === 'total' ? 'active' : ''} onClick={() => pick(MODE_KEY, 'total', setMode)}>Total</button>
            </div>
          )}
        </div>
      </div>

      <div className="nwt-body">
        <div ref={ref} className="nwt-plot">
          <svg width="100%" height={H} viewBox={`0 0 ${w} ${H}`} preserveAspectRatio="none" role="img"
            aria-label={`Net worth from ${fmtCompact(pts[0].value)} in ${pts[0].month} to ${fmtCompact(latest.value)} in ${latest.month}`}
            onMouseMove={onMove} onMouseLeave={() => setHover(null)}>
            {ticks.map((t, i) => (
              <g key={i}>
                <line x1={pad.l} x2={w - pad.r} y1={y(t)} y2={y(t)} stroke="var(--line-2)" />
                <text x={pad.l - 6} y={y(t) + 3.5} fontSize="10" fill="var(--ink-3)" textAnchor="end" fontWeight="600">{fmtCompact(t)}</text>
              </g>
            ))}
            {bands.map(b => (
              <path key={b.k} d={b.d} fill={b.k === 'loans' ? LOANS : ED_COL[b.k]} stroke="var(--bg)" strokeWidth="1" />
            ))}
            {!byClass && <path d={`${line} L${x(pts.length - 1)} ${pad.t + ih} L${x(0)} ${pad.t + ih} Z`} fill="var(--accent)" opacity=".1" />}
            {byClass && loans > 0 && <line x1={pad.l} x2={w - pad.r} y1={y(0)} y2={y(0)} stroke="var(--ink-3)" />}
            <path d={line} fill="none" stroke={byClass ? 'var(--ink)' : 'var(--accent)'} strokeWidth={byClass ? 2.5 : 2} strokeLinejoin="round" />
            {pts.map((r, i) => showTick(i) && (
              <text key={r.month} x={x(i)} y={H - 6} fontSize="10" fill="var(--ink-3)" textAnchor="middle" fontWeight="600">{r.month}</text>
            ))}
            {hv && <line x1={x(hover)} x2={x(hover)} y1={pad.t} y2={pad.t + ih} stroke="var(--ink-2)" strokeWidth="1" />}
            {hv && <circle cx={x(hover)} cy={y(hv.value)} r="3.5" fill="var(--ink)" stroke="var(--surface)" strokeWidth="2" />}
          </svg>
          {hv && (
            <div className="nwt-tip" style={{ left: `${(x(hover) / w) * 100}%`, transform: hover > pts.length / 2 ? 'translateX(calc(-100% - 10px))' : 'translateX(10px)' }}>
              <div className="nwt-tip-month">{hv.month}</div>
              <div><strong>{fmtCompact(hv.value)}</strong> net worth</div>
              {hasBreakdown(hv) && hv.invested > 0 && <div className="nwt-tip-sub">{fmtCompact(assetsOf(hv) - hv.invested)} above cost</div>}
            </div>
          )}
        </div>

        {byClass && legendRow && (
          <ul className="nwt-legend" aria-label={`Breakdown, ${legendRow.month}`}>
            <li className="nwt-legend-month">{legendRow.month}</li>
            {CLASSES.filter(k => (legendRow[k] || 0) > 0).map(k => (
              <li key={k}><span className="sw" style={{ background: ED_COL[k] }} />{ED_LABEL[k]}<b>{fmtCompact(legendRow[k])}</b></li>
            ))}
            {(legendRow.loans || 0) > 0 && <li><span className="sw" style={{ background: LOANS }} />Loans (below 0)<b>−{fmtCompact(legendRow.loans)}</b></li>}
            <li className="nwt-legend-total"><span className="sw nwt-line" />Net worth<b>{fmtCompact(legendRow.value)}</b></li>
          </ul>
        )}
      </div>
      {byClass && (
        <p className="nwt-note">Bands above zero are what the family owns; the band below is what it owes. The line is net worth: owned minus owed.</p>
      )}
      {pendingSplit && (
        <p className="nwt-note">The split by asset class starts from {split[0].month} and appears once a second month is recorded.</p>
      )}
    </section>
  )
}

function area(rows, lo, hi, x, y) {
  const up = rows.map((_, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(hi(i)).toFixed(1)}`).join(' ')
  const down = rows.map((_, i) => rows.length - 1 - i).map(i => `L${x(i).toFixed(1)} ${y(lo(i)).toFixed(1)}`).join(' ')
  return `${up} ${down} Z`
}
