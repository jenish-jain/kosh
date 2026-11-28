import { daysLeft } from './countdown.js'

// The deposit "name" field is the bank / institution (see AddModal), but in
// practice it carries the bank's product name too: "Axis Bank", "Axis Bank
// ARIC", "Axis Bank ARD", "DCB", "DCB Bank Resident RIC". Product codes are
// open-ended, so instead of stripping them we recognise the bank from the
// start of the name.
//
// Patterns are anchored at the start, and the longer names come first, so
// "Indian Overseas Bank" never matches "Indian Bank" and "Kotak Mahindra"
// never matches "Mahindra Finance".
const KNOWN = [
  ['State Bank of India',      /^(sbi|state bank of india)\b/],
  ['HDFC Bank',                /^hdfc\b/],
  ['ICICI Bank',               /^icici\b/],
  ['Axis Bank',                /^axis\b/],
  ['Kotak Mahindra Bank',      /^kotak\b/],
  ['IDFC First Bank',          /^idfc\b/],
  ['IndusInd Bank',            /^indusind\b/],
  ['Yes Bank',                 /^yes\b/],
  ['DCB Bank',                 /^dcb\b/],
  ['RBL Bank',                 /^rbl\b/],
  ['Federal Bank',             /^federal\b/],
  ['Bandhan Bank',             /^bandhan\b/],
  ['IDBI Bank',                /^idbi\b/],
  ['South Indian Bank',        /^south indian\b/],
  ['Karnataka Bank',           /^karnataka bank\b/],
  ['Karur Vysya Bank',         /^(kvb|karur vysya)\b/],
  ['City Union Bank',          /^(cub|city union)\b/],
  ['Tamilnad Mercantile Bank', /^(tmb|tamilnad mercantile)\b/],
  ['J&K Bank',                 /^(j ?& ?k|jk|jammu (and|&) kashmir) bank\b/],
  ['Bank of Baroda',           /^(bob|bank of baroda)\b/],
  ['Bank of Maharashtra',      /^(bom|bank of maharashtra)\b/],
  ['Bank of India',            /^(boi|bank of india)\b/],
  ['Canara Bank',              /^canara\b/],
  ['Punjab & Sind Bank',       /^punjab (and |& )?sind\b/],
  ['Punjab National Bank',     /^(pnb|punjab national)\b/],
  ['Union Bank of India',      /^union bank\b/],
  ['Indian Overseas Bank',     /^(iob|indian overseas)\b/],
  ['Indian Bank',              /^indian bank\b/],
  ['Central Bank of India',    /^central bank\b/],
  ['UCO Bank',                 /^uco\b/],
  ['AU Small Finance Bank',    /^au (small finance|sfb|bank)\b/],
  ['Equitas Small Finance Bank',  /^equitas\b/],
  ['Ujjivan Small Finance Bank',  /^ujjivan\b/],
  ['Utkarsh Small Finance Bank',  /^utkarsh\b/],
  ['Suryoday Small Finance Bank', /^suryoday\b/],
  ['Unity Small Finance Bank',    /^unity\b/],
  ['Jana Small Finance Bank',     /^jana\b/],
  ['ESAF Small Finance Bank',     /^esaf\b/],
  ['Shivalik Small Finance Bank', /^shivalik\b/],
  ['Post Office',              /^(post office|india post)\b/],
  ['Bajaj Finance',            /^bajaj\b/],
  ['Shriram Finance',          /^shriram\b/],
  ['Mahindra Finance',         /^mahindra finance\b/],
]

const KIND_SUFFIX = /\s*[-–(]?\s*\b(fixed deposit|recurring deposit|deposit|fd|rd)\b\s*\)?\s*$/i

export function institutionOf(name) {
  const raw = (name || '').trim()
  const norm = raw.toLowerCase().replace(/[^a-z0-9& ]+/g, ' ').replace(/\s+/g, ' ').trim()
  for (const [label, re] of KNOWN) if (re.test(norm)) return label

  // Unknown institution: drop a trailing FD/RD word, then anything after the
  // word "Bank" (product codes), e.g. "Northgate Bank Resident RIC" → "Northgate Bank".
  const label = raw.replace(KIND_SUFFIX, '').trim().replace(/^(.+?\bbank)\b.*$/i, '$1')
  return label || 'Unnamed'
}

// groupByInstitution(rows) — one entry per bank, sorted by invested desc:
//   { key, label, count, matured, invested, value, earned }
// "invested" and "value" use the same fields as the table totals
// (principal, current_value), so the per-bank figures sum to the TotalsBar.
export function groupByInstitution(rows) {
  const byKey = new Map()
  for (const r of rows) {
    const label = institutionOf(r.name)
    const key = label.toLowerCase().replace(/\s+/g, ' ')
    let g = byKey.get(key)
    if (!g) {
      g = { key, label, count: 0, matured: 0, invested: 0, value: 0, earned: 0 }
      byKey.set(key, g)
    }
    const dl = daysLeft(r.matures)
    g.count += 1
    if (dl !== null && dl < 0) g.matured += 1
    g.invested += r.principal || 0
    g.value += r.current_value || 0
  }
  return [...byKey.values()]
    .map(g => ({ ...g, earned: g.value - g.invested }))
    .sort((a, b) => b.invested - a.invested)
}
