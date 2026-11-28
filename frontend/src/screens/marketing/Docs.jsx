import { Link } from 'react-router-dom'
import MarketingLayout, { Container } from './MarketingLayout.jsx'
import { KICK, SERIF } from '../../data/tokens.js'
import { useDocumentTitle } from '../../data/useDocumentTitle.js'
import { useHosted } from '../../data/serverMode.js'

const SECTIONS = [
  { id: 'quick-start', label: 'Quick start' },
  { id: 'your-sheet', label: 'Connect your own Google Sheet' },
  { id: 'sign-in', label: 'Adding Google Sign-In' },
  { id: 'family-sharing', label: 'Sharing with family' },
  { id: 'ai', label: 'AI features' },
  { id: 'metal-rates', label: 'Gold & silver rates' },
  { id: 'fund-overlap', label: 'Fund overlap' },
  { id: 'deploying', label: 'Deploying' },
]

function Code({ children }) {
  return (
    <pre style={{
      background: 'var(--surface-2)', border: '1px solid var(--line)', borderRadius: 6,
      padding: '12px 16px', fontSize: 12.5, lineHeight: 1.7, overflowX: 'auto',
      fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
    }}>
      {children}
    </pre>
  )
}

function Section({ id, title, children }) {
  return (
    <section id={id} style={{ paddingTop: 48, scrollMarginTop: 90 }}>
      <div style={{ fontFamily: SERIF, fontSize: 22, fontWeight: 600, marginBottom: 16 }}>{title}</div>
      <div style={{ fontSize: 14.5, color: 'var(--ink-2)', lineHeight: 1.8 }}>{children}</div>
    </section>
  )
}

export default function Docs() {
  useDocumentTitle('Documentation — Kosh')
  const hosted = useHosted()
  return (
    <MarketingLayout>
      <Container style={{ paddingTop: 64, paddingBottom: 16, textAlign: 'center' }}>
        <div style={{ ...KICK, marginBottom: 14 }}>Documentation</div>
        <h1 style={{ fontFamily: SERIF, fontSize: 38, fontWeight: 600, margin: '0 0 16px', letterSpacing: '-.01em' }}>
          Self-hosting Kosh
        </h1>
        <p style={{ fontSize: 15, color: 'var(--ink-3)', lineHeight: 1.7, maxWidth: 560, margin: '0 auto' }}>
          Runs entirely on infrastructure you control — your own Google account, your own spreadsheet,
          your own server. This is the overview; the{' '}
          <a href="https://github.com/jenish-jain/kosh/blob/master/docs/SELF_HOSTING.md" target="_blank" rel="noopener noreferrer" style={{ color: 'var(--accent-ink)', fontWeight: 600 }}>
            full reference guide
          </a>{' '}
          on GitHub has every tab schema and environment variable in detail.
        </p>
        {hosted && <p style={{ fontSize: 13.5, color: 'var(--ink-3)', lineHeight: 1.7, maxWidth: 560, margin: '14px auto 0' }}>
          Rather not run it yourself? <Link to="/pricing" style={{ color: 'var(--accent-ink)', fontWeight: 600 }}>Hosted Kosh</Link> is
          the same app, run for you, with your data still in a Sheet in your own Drive.
        </p>}
      </Container>

      <Container style={{ maxWidth: 680, paddingTop: 32, paddingBottom: 72 }}>
        <div style={{ border: '1px solid var(--line)', borderRadius: 8, padding: '18px 20px', marginBottom: 8 }}>
          <div style={{ ...KICK, marginBottom: 10 }}>On this page</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            {SECTIONS.map(s => (
              <a key={s.id} href={`#${s.id}`} style={{ fontSize: 13.5, fontWeight: 600, color: 'var(--ink-2)', textDecoration: 'none' }}>
                {s.label}
              </a>
            ))}
          </div>
        </div>

        <Section id="quick-start" title="Quick start">
          <p>
            Local dev mode needs nothing beyond the repo itself — it serves sample data and skips auth
            entirely, so you can try the full UI in under a minute.
          </p>
          <Code>{`git clone https://github.com/jenish-jain/kosh.git
cd kosh
make install   # first time only — Go + npm dependencies
make dev       # Go API on :8080, Vite on :5173`}</Code>
          <p>
            Open <strong>localhost:5173</strong>. Nothing you do here touches a real spreadsheet —
            mutations are no-ops in dev mode.
          </p>
        </Section>

        <Section id="your-sheet" title="Connect your own Google Sheet">
          <p>This is the step that turns Kosh from a demo into your actual ledger.</p>
          <ol style={{ paddingLeft: 20, margin: 0 }}>
            <li style={{ marginBottom: 10 }}>Create a spreadsheet in Google Sheets — Kosh auto-creates the required tabs (with correct headers) on first run against an empty sheet.</li>
            <li style={{ marginBottom: 10 }}>In <a href="https://console.cloud.google.com" target="_blank" rel="noopener noreferrer" style={{ color: 'var(--accent-ink)' }}>Google Cloud Console</a>, enable the Sheets API and create a service account with Editor access. Download its JSON key as <code>backend/credentials.json</code>.</li>
            <li style={{ marginBottom: 10 }}>Share your spreadsheet with the service account's email address.</li>
            <li>Set <code>SPREADSHEET_ID</code> in <code>backend/.env</code> (the long ID in the sheet's URL), then <code>make dev</code> again — a <code>✓ Connected to Google Sheets</code> line replaces the dev-mode banner.</li>
          </ol>
        </Section>

        <Section id="sign-in" title="Adding Google Sign-In">
          <p>
            Without sign-in, anyone who can reach your server can see and edit your data. For a private
            deploy reachable from the internet, restrict access to specific accounts — yourself and your
            family:
          </p>
          <Code>{`GOOGLE_CLIENT_ID=xxxxxxxxxx.apps.googleusercontent.com
SESSION_SECRET=$(openssl rand -base64 32)
ALLOWED_EMAILS=you@gmail.com,partner@gmail.com`}</Code>
          <p>
            Auth is entirely optional — leave these unset to run open on a trusted machine. Whenever
            sign-in is enabled, the login screen also offers a read-only <strong>Try the demo</strong> mode
            with no Google account needed — no extra setup required, it's what powers this site's own demo.
          </p>
        </Section>

        <Section id="family-sharing" title="Sharing with family">
          <p>
            Give parents or a spouse a read-only view of the whole-family report without a password or a
            Google account. Each person gets their own link and unlocks it with a 6-digit code from an
            authenticator app on their phone. No SMS provider is involved. With sign-in set up, add:
          </p>
          <Code>{'SHARE_ENCRYPTION_KEY=$(openssl rand -hex 32)'}</Code>
          <p>
            A share icon then appears in the top bar. Add a family member, have them scan the one-time
            setup QR into their authenticator app (in person, never over chat), then send them their link.
            They're asked for a fresh code every 24 hours, and you can revoke, reset or audit each person
            from the same screen.
          </p>
        </Section>

        <Section id="ai" title="AI features">
          <p>
            Three optional capabilities are powered by Claude, all reading only your own data: extracting
            fields from uploaded FD/insurance/NPS documents, tax-saving recommendations, and investment
            suggestions (matured deposits, overlapping or lagging funds, tax-efficient switches) grounded in
            your actual holdings and returns. Every number is computed by Kosh; the AI only ranks and explains.
            All three need an{' '}
            <a href="https://console.anthropic.com" target="_blank" rel="noopener noreferrer" style={{ color: 'var(--accent-ink)' }}>Anthropic API key</a>:
          </p>
          <Code>{'ANTHROPIC_API_KEY=sk-ant-...'}</Code>
          <p>Without it, these features are simply unavailable — the rest of the app works normally.</p>
        </Section>

        <Section id="metal-rates" title="Gold & silver rates">
          <p>
            Gold and silver holdings are valued at the latest rate published by{' '}
            <a href="https://ibjarates.com" target="_blank" rel="noopener noreferrer" style={{ color: 'var(--accent-ink)' }}>IBJA</a>{' '}
            (999 purity, per gram, excluding GST and making charges), refreshed hourly — no setup needed.
            Only the public rate page is fetched; none of your data leaves your server. To turn it off and
            keep typing <code>today_price</code> into the sheet yourself:
          </p>
          <Code>{'LIVE_METAL_RATES=false'}</Code>
          <p>If IBJA can't be reached, the sheet's <code>today_price</code> is used instead.</p>
        </Section>

        <Section id="fund-overlap" title="Fund overlap">
          <p>
            Under the mutual fund table, Kosh shows which of your funds hold the same stocks, and what you
            really own once every fund is looked through to its stocks and sectors — weighed by current
            value or by monthly SIP. It works from each fund's monthly portfolio, which every AMC publishes
            as an Excel file. Download one and import it, from the <code>backend/</code> folder:
          </p>
          <Code>{`go run ./cmd/holdings status            # which funds need a portfolio
go run ./cmd/holdings import --dry-run \\
  --fund "Parag Parikh Flexi Cap Fund Direct Growth" \\
  --scheme "Parag Parikh Flexi Cap Fund" --file PPFCF.xlsx`}</Code>
          <p>
            Drop <code>--dry-run</code> to save it. With Claude Code, <code>/kosh-holdings</code> finds and
            downloads the files for you (recipes for PPFAS, Quant, HDFC, Tata, Nippon India, PGIM India
            and Axis) and imports them after you confirm. Self-hosted only for now; repeat monthly.
          </p>
        </Section>

        <Section id="deploying" title="Deploying">
          <p>
            Kosh ships as a single Docker image — a static frontend served by the same Go binary that
            serves the API, so there's exactly one process to run anywhere that runs a Dockerfile
            (Cloud Run, Fly.io, Render, a VPS).
          </p>
          <Code>{`docker build -t kosh .
docker run -p 8080:8080 \\
  -e SPREADSHEET_ID=your_spreadsheet_id \\
  -e GOOGLE_CREDENTIALS_B64=$(base64 -i backend/credentials.json) \\
  kosh`}</Code>
          <p>
            The full guide covers Cloud Run specifically (including a GitHub Actions example for
            continuous deployment) and the complete environment variable reference.
          </p>
        </Section>
      </Container>
    </MarketingLayout>
  )
}
