// API client — talks to Go backend at /api/*
// In dev mode the Go server returns dev_data.json

const BASE = '/api'

let _cache = null

// Hosted: HTTP 402 means the household's plan doesn't include this; the
// server says why.
async function mutationError(what, res) {
  if (res.status === 402) {
    const body = await res.text().catch(() => '')
    return new Error(body.trim() || 'Your plan doesn\'t include this. Subscribe to keep editing.')
  }
  return new Error(`${what} failed: ${res.status}`)
}

export async function fetchData() {
  const res = await fetch(`${BASE}/data`)
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(body.trim() || `Server error ${res.status}`)
  }
  _cache = await res.json()
  return _cache
}

export function getCached() {
  return _cache
}

export async function addRow(sheet, data) {
  const res = await fetch(`${BASE}/${sheet}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  if (!res.ok) throw await mutationError('Add', res)
  return res.json()
}

export async function updateRow(sheet, id, patch) {
  const res = await fetch(`${BASE}/${sheet}/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(patch),
  })
  if (!res.ok) throw await mutationError('Update', res)
  return res.json()
}

export async function deleteRow(sheet, id) {
  const res = await fetch(`${BASE}/${sheet}/${id}`, { method: 'DELETE' })
  if (!res.ok) throw await mutationError('Delete', res)
  return res.json()
}

// AI investment suggestions. A 404 means the server has no AI provider
// configured (the route isn't registered then).
export async function generateInvestRecommendations() {
  const res = await fetch(`${BASE}/investments/recommendations/generate`, { method: 'POST' })
  if (res.status === 404) throw new Error('AI isn’t turned on for this Kosh server. Set AI_ENABLED=true and an AI provider to use suggestions.')
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    let msg = body.trim()
    try { msg = JSON.parse(msg).error || msg } catch { /* plain text */ }
    throw new Error(msg || `Server error ${res.status}`)
  }
  return res.json()
}

export async function generateTaxRecommendations(regime) {
  const res = await fetch(`${BASE}/tax/recommendations/generate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ regime }),
  })
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(body.trim() || `Server error ${res.status}`)
  }
  return res.json()
}

export async function proposeTaxRules(proposal) {
  const res = await fetch(`${BASE}/tax/rules/propose`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(proposal),
  })
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(body.trim() || `Server error ${res.status}`)
  }
  return res.json()
}

export async function approveTaxRule(id) {
  const res = await fetch(`${BASE}/tax/rules/${id}/approve`, { method: 'POST' })
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(body.trim() || `Server error ${res.status}`)
  }
  return res.json()
}

export async function rejectTaxRule(id) {
  const res = await fetch(`${BASE}/tax/rules/${id}/reject`, { method: 'POST' })
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(body.trim() || `Server error ${res.status}`)
  }
  return res.json()
}

export async function chatMessage(messages) {
  const res = await fetch(`${BASE}/chat`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ messages }),
  })
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(body.trim() || `Server error ${res.status}`)
  }
  const data = await res.json()
  return data.reply
}
