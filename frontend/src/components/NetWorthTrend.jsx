import { useEffect, useRef, useState } from 'react'
import { fmtCompact } from '../data/format.js'
import { ED_COL, ED_LABEL } from '../data/constants.js'
import { KICK } from '../data/tokens.js'
import { CLASSES, RANGES, inRange, change, hasBreakdown, assetsOf } from '../data/trend.js'

const RANGE_KEY = 'kosh.trend.range'
const MODE_KEY = 'kosh.trend.mode'
const read = (k, ok, fallback) => { try { const v = localStorage.getItem(k); return ok.includes(v) ? v : fallback } catch { return fallback } }
const write = (k, v) => { try { localStorage.setItem(k, v) } catch { /* storage blocked */ } }

// Months recorded before the per-class columns existed: a neutral band.
const TOTAL_ONLY = 'var(--line)'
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
  const anyBreakdown = rows.some(hasBreakdown)
  const byClass = mode === 'class' && anyBreakdown
  const latest = rows[rows.length - 1]

  // Geometry. The y-axis starts at 0 when stacking (areas must sit on the
  // baseline), and hugs the data for the plain line.
  const H = 200, pad = { l: 44, r: 10, t: 10, b: 24 }
  const iw = Math.max(w - pad.l - pad.r, 40), ih = H - pad.t - pad.b
  const tops = rows.map(r => byClass ? Math.max(hasBreakdown(r) ? assetsOf(r) : r.value, r.value) : r.value)
  const vals = rows.map(r => r.value)
  const max = Math.max(...tops) * 1.04
  const min = byClass ? 0 : Math.min(...vals) * 0.97
  const x = i => pad.l + (i / (rows.length - 1)) * iw
  const y = v => pad.t + ih - ((v - min) / (max - min || 1)) * ih
  const ticks = [min, min + (max - min) / 2, max]
  // Month labels every `step` months, roughly 70px apart, always the last
  // one, and never one crowding it.
  const step = Math.max(1, Math.ceil(rows.length / Math.max(2, Math.floor(iw / 70))))
  const last = rows.length - 1
  const showTick = i => i === last || (i % step === 0 && last - i >= step * 0.75)

  // Stacked bands, bottom-up in ED order; total-only months fill to net worth.
  const bands = []
  if (byClass) {
    const base = rows.map(() => 0)
    for (const k of CLASSES) {
      if (!rows.some(r => hasBreakdown(r) && (r[k] || 0) > 0)) continue
      const lo = base.slice()
      rows.forEach((r, i) => { if (hasBreakdown(r)) base[i] += r[k] || 0 })
      bands.push({ k, d: area(rows, i => lo[i], i => base[i], x, y) })
    }
    if (rows.some(r => !hasBreakdown(r)))
      bands.unshift({ k: 'old', d: area(rows, () => 0, i => hasBreakdown(rows[i]) ? 0 : rows[i].value, x, y) })
  }
  const line = rows.map((r, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(r.value).toFixed(1)}`).join(' ')

  const onMove = e => {
    const box = e.currentTarget.getBoundingClientRect()
    const px = (e.clientX - box.left) * (w / box.width)
    setHover(Math.max(0, Math.min(rows.length - 1, Math.round(((px - pad.l) / iw) * (rows.length - 1)))))
  }
  const hv = hover != null ? rows[hover] : null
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
          {anyBreakdown && (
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
            aria-label={`Net worth from ${fmtCompact(rows[0].value)} in ${rows[0].month} to ${fmtCompact(latest.value)} in ${latest.month}`}
            onMouseMove={onMove} onMouseLeave={() => setHover(null)}>
            {ticks.map((t, i) => (
              <g key={i}>
                <line x1={pad.l} x2={w - pad.r} y1={y(t)} y2={y(t)} stroke="var(--line-2)" />
                <text x={pad.l - 6} y={y(t) + 3.5} fontSize="10" fill="var(--ink-3)" textAnchor="end" fontWeight="600">{fmtCompact(t)}</text>
              </g>
            ))}
            {bands.map(b => (
              <path key={b.k} d={b.d} fill={b.k === 'old' ? TOTAL_ONLY : ED_COL[b.k]} stroke="var(--bg)" strokeWidth="1" />
            ))}
            {!byClass && <path d={`${line} L${x(rows.length - 1)} ${pad.t + ih} L${x(0)} ${pad.t + ih} Z`} fill="var(--accent)" opacity=".1" />}
            <path d={line} fill="none" stroke={byClass ? 'var(--ink)' : 'var(--accent)'} strokeWidth="2" strokeLinejoin="round"
              strokeDasharray={byClass ? '4 3' : undefined} />
            {rows.map((r, i) => showTick(i) && (
              <text key={r.month} x={x(i)} y={H - 6} fontSize="10" fill="var(--ink-3)" textAnchor="middle" fontWeight="600">{r.month}</text>
            ))}
            {hv && <line x1={x(hover)} x2={x(hover)} y1={pad.t} y2={pad.t + ih} stroke="var(--ink-2)" strokeWidth="1" />}
            {hv && <circle cx={x(hover)} cy={y(hv.value)} r="3.5" fill="var(--ink)" stroke="var(--surface)" strokeWidth="2" />}
          </svg>
          {hv && (
            <div className="nwt-tip" style={{ left: `${(x(hover) / w) * 100}%`, transform: hover > rows.length / 2 ? 'translateX(calc(-100% - 10px))' : 'translateX(10px)' }}>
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
            {(legendRow.loans || 0) > 0 && <li><span className="sw nwt-dash" />Loans<b>−{fmtCompact(legendRow.loans)}</b></li>}
            <li className="nwt-legend-total"><span className="sw nwt-dash" />Net worth<b>{fmtCompact(legendRow.value)}</b></li>
          </ul>
        )}
      </div>
      {byClass && rows.some(r => !hasBreakdown(r)) && (
        <p className="nwt-note">Grey months were recorded before Kosh split net worth by class, so they show the total only.</p>
      )}
    </section>
  )
}

function area(rows, lo, hi, x, y) {
  const up = rows.map((_, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(hi(i)).toFixed(1)}`).join(' ')
  const down = rows.map((_, i) => rows.length - 1 - i).map(i => `L${x(i).toFixed(1)} ${y(lo(i)).toFixed(1)}`).join(' ')
  return `${up} ${down} Z`
}
