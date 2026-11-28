// Fund overlap: which stocks the family's mutual funds share, worked out
// from each fund's published monthly portfolio (data.fund_holdings, imported
// with `go run ./cmd/holdings import`). Holdings carry ISINs, so the same
// company is matched across AMCs however each one spells its name.

// Holding kinds that count as stock exposure. Arbitrage ("hedged")
// positions are offset by futures, REITs aren't company stock, and debt and
// cash rows aren't stored at all.
const STOCK_KINDS = new Set(['equity', 'foreign'])

// Pairs sharing at least this much are flagged: half their portfolios are
// the same stocks at the same weights.
export const HIGH_OVERLAP = 0.5
// Funds linked by pairs at or above this are grouped as "alike".
export const CLUSTER_OVERLAP = 0.4
// A fund sharing less than this with every other one "adds variety".
export const DISTINCT_OVERLAP = 0.15

const norm = s => (s || '').trim().toLowerCase().replace(/\s+/g, ' ')

// "Axis Focused Direct Plan Growth" → "Axis Focused"
export function shortFund(name) {
  const s = (name || '')
    .replace(/\s*[-–]\s*(direct|regular)\b.*$/i, '')
    .replace(/\b(direct|regular)\b|\bplan\b|\bgrowth\b|\boption\b|\bfund\b/gi, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return s || (name || '').trim()
}

// AMCs differ in case ("SUN PHARMACEUTICAL INDUSTRIES LTD" vs "Sun Pharmaceutical
// Industries Limited"); show the first name that isn't shouted.
const shouted = s => s === s.toUpperCase() && /[A-Z]/.test(s)
// Short words are usually acronyms (ITC, SBI, TVS, HCL) and stay capitalised.
const SMALL = { LTD: 'Ltd', AND: 'and', OF: 'of', THE: 'the', CO: 'Co' }
const titleCase = s => s.replace(/[A-Za-z][A-Za-z']*/g, w =>
  SMALL[w] || (w.length <= 3 ? w : w[0] + w.slice(1).toLowerCase()))

// Stock weights per ISIN for one fund (equity + foreign rows summed).
function stockWeights(holdings) {
  const w = new Map()
  for (const h of holdings || []) {
    if (!STOCK_KINDS.has(h.kind) || !h.isin) continue
    w.set(h.isin, (w.get(h.isin) || 0) + (h.weight || 0))
  }
  return w
}

// overlapOf(a, b) — the share of portfolio two funds have in common: for each
// stock both hold, the smaller of the two weights, summed. 0 = nothing
// shared, 1 = identical portfolios.
export function overlapOf(a, b) {
  let overlap = 0, common = 0
  for (const [isin, wa] of a) {
    const wb = b.get(isin)
    if (wb === undefined) continue
    overlap += Math.min(wa, wb)
    common += 1
  }
  return { overlap, common }
}

// fundOverlap(mfRows, fundHoldings, basis) → the overlap view's numbers.
//
//   mfRows        MF rows in scope (one member or the whole family)
//   fundHoldings  data.fund_holdings
//   basis         'value' weighs funds by current value, 'sip' by monthly SIP
//
// Returns
//   funds     [{ name, amount, asOf, stockShare }] funds with a portfolio, by amount
//   missing   names of non-debt funds (with money in this basis) lacking one
//   noStocks  funds whose portfolio holds no stocks (e.g. overnight, gilt)
//   amount    total ₹ in `funds` — the base for every share below
//   stocks    [{ isin, name, sector, amount, share, funds: [name] }] by amount
//   sectors   [{ sector, amount, share }] by amount
//   pairs     [{ a, b, overlap, common, shared, inBoth }] every pair, by overlap
//   clusters  groups of funds that are alike (see groupAlike)
//   distinct  funds that share little with every other fund
//   oldestAsOf  the stalest portfolio date among `funds`
export function fundOverlap(mfRows, fundHoldings, basis = 'value') {
  const portfolios = new Map()
  for (const f of fundHoldings || []) portfolios.set(norm(f.fund), f)

  // The same fund held by several members is one fund here.
  const byName = new Map()
  for (const r of mfRows || []) {
    const k = norm(r.name)
    if (!k) continue
    const amt = basis === 'sip' ? (r.sip || 0) : (r.current || 0)
    const g = byName.get(k) || { name: r.name.trim(), category: r.category, amount: 0 }
    g.amount += amt
    byName.set(k, g)
  }

  const funds = [], missing = [], noStocks = []
  for (const [k, g] of byName) {
    if (g.amount <= 0) continue
    const p = portfolios.get(k)
    if (!p) {
      if (norm(g.category) !== 'debt') missing.push(g.name)
      continue
    }
    const weights = stockWeights(p.holdings)
    if (weights.size === 0) { noStocks.push(g.name); continue }
    let stockShare = 0
    for (const w of weights.values()) stockShare += w
    funds.push({ name: g.name, amount: g.amount, asOf: p.as_of || '', stockShare, weights, holdings: p.holdings })
  }
  funds.sort((a, b) => b.amount - a.amount)
  const amount = funds.reduce((s, f) => s + f.amount, 0)

  // Look-through: ₹ in each stock and sector across all funds.
  const stocks = new Map(), sectors = new Map()
  for (const f of funds) {
    const seen = new Set()
    for (const h of f.holdings || []) {
      if (!STOCK_KINDS.has(h.kind) || !h.isin) continue
      const amt = f.amount * (h.weight || 0)
      let s = stocks.get(h.isin)
      if (!s) {
        s = { isin: h.isin, name: h.name || h.isin, sector: h.sector || '', amount: 0, funds: [] }
        stocks.set(h.isin, s)
      }
      if (shouted(s.name) && h.name && !shouted(h.name)) s.name = h.name
      if (!s.sector && h.sector) s.sector = h.sector
      s.amount += amt
      if (!seen.has(h.isin)) { s.funds.push(f.name); seen.add(h.isin) }

      const sk = norm(h.sector) || 'other'
      const sec = sectors.get(sk) || { sector: h.sector || 'Other', amount: 0 }
      sec.amount += amt
      sectors.set(sk, sec)
    }
  }
  const share = x => ({ ...x, share: amount > 0 ? x.amount / amount : 0 })
  const stockList = [...stocks.values()]
    .map(s => share({ ...s, name: shouted(s.name) ? titleCase(s.name) : s.name }))
    .sort((a, b) => b.amount - a.amount)
  const sectorList = [...sectors.values()].map(share).sort((a, b) => b.amount - a.amount)

  // Every pair, including ones with nothing in common (the matrix shows
  // them), each with its shared stocks largest-common-weight first.
  const pairs = []
  for (let i = 0; i < funds.length; i++)
    for (let j = i + 1; j < funds.length; j++) {
      const a = funds[i], b = funds[j]
      const { overlap, common } = overlapOf(a.weights, b.weights)
      const shared = []
      for (const [isin, wa] of a.weights) {
        const wb = b.weights.get(isin)
        if (wb === undefined) continue
        const s = stocks.get(isin)
        shared.push({ isin, name: s ? (shouted(s.name) ? titleCase(s.name) : s.name) : isin, sector: s?.sector || '', a: wa, b: wb })
      }
      shared.sort((x, y) => Math.min(y.a, y.b) - Math.min(x.a, x.b))
      // ₹ of the family's money sitting in the shared stocks, across both funds.
      const inBoth = shared.reduce((t, r) => t + r.a * a.amount + r.b * b.amount, 0)
      pairs.push({ a: a.name, b: b.name, overlap, common, shared, inBoth })
    }
  pairs.sort((x, y) => y.overlap - x.overlap)

  const asOfs = funds.map(f => f.asOf).filter(Boolean).sort()
  const plain = funds.map(({ name, amount, asOf, stockShare }) => ({ name, amount, asOf, stockShare }))
  return {
    funds: plain,
    missing, noStocks, amount,
    stocks: stockList, sectors: sectorList, pairs,
    ...groupAlike(plain, pairs),
    oldestAsOf: asOfs[0] || '',
  }
}

// groupAlike joins funds linked by pairs at or above CLUSTER_OVERLAP (so A~B
// and B~C make one group of three), and picks out funds that share less
// than DISTINCT_OVERLAP with every other fund.
//   clusters  [{ funds: [{name, amount}], avg, max, amount }] strongest first
//   distinct  [name]
export function groupAlike(funds, pairs) {
  const parent = new Map(funds.map(f => [f.name, f.name]))
  const find = x => parent.get(x) === x ? x : (parent.set(x, find(parent.get(x))), parent.get(x))
  for (const p of pairs) if (p.overlap >= CLUSTER_OVERLAP) parent.set(find(p.a), find(p.b))

  const groups = new Map()
  for (const f of funds) {
    const root = find(f.name)
    groups.set(root, [...(groups.get(root) || []), f])
  }
  const clusters = []
  for (const g of groups.values()) {
    if (g.length < 2) continue
    const names = new Set(g.map(f => f.name))
    const inside = pairs.filter(p => names.has(p.a) && names.has(p.b))
    clusters.push({
      funds: [...g].sort((x, y) => y.amount - x.amount),
      avg: inside.reduce((t, p) => t + p.overlap, 0) / inside.length,
      max: Math.max(...inside.map(p => p.overlap)),
      amount: g.reduce((t, f) => t + f.amount, 0),
    })
  }
  clusters.sort((x, y) => y.max - x.max)

  const distinct = funds.length < 2 ? [] : funds
    .filter(f => pairs.every(p => (p.a !== f.name && p.b !== f.name) || p.overlap < DISTINCT_OVERLAP))
    .map(f => f.name)
  return { clusters, distinct }
}
