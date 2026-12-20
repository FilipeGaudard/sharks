import type { PhaseProps } from '../screens/Game'
import { Panel, SharkAvatar } from '../components/pixel'
import { CompanyHeader } from '../components/CompanyCard'
import { brl, pct, SEGMENTS, STYLES, stars } from '../lib/format'

export function PortfolioPhase({ s, act, busy }: PhaseProps) {
  const me = s.players.find((p) => p.id === s.me)
  return (
    <div className="space-y-3">
      <Panel title="📊 Carteiras">
        <p className="text-xl text-muted mb-3">Os negócios estão fechados. Agora o tempo passa: 4 anos de mercado. O dinheiro que sobrou rende 6% ao ano.</p>
        <div className="grid sm:grid-cols-2 gap-3">
          {s.players.map((p) => {
            const hold = s.companies.filter((c) => c.winner_id === p.id)
            return (
              <div key={p.id} className={`bg-ink/60 p-3 ${p.id === s.me ? 'ring-4 ring-gold/60' : ''}`}>
                <div className="flex items-center gap-2 mb-2">
                  <SharkAvatar skin={p.avatar} size={40} />
                  <div className="flex-1 min-w-0">
                    <div className="truncate">{p.is_bot && '🤖 '}{p.nickname}</div>
                    <div className="text-base text-muted">{p.specialty && SEGMENTS[p.specialty].icon} {p.style && STYLES[p.style].label} · <span className="text-gold">{stars(p.reputation)}</span></div>
                  </div>
                  <div className="text-money text-xl">{brl(p.cash)}</div>
                </div>
                {hold.length === 0 ? <p className="text-muted text-lg">Não investiu em nada.</p> : (
                  <ul className="space-y-2">
                    {hold.map((c) => (
                      <li key={c.idx}>
                        <CompanyHeader c={c} small />
                        <div className="text-lg text-muted">{brl(c.deal_amount)} por {pct(c.deal_percent)}%{p.specialty === c.segment && <span className="text-money"> · especialista</span>}</div>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            )
          })}
        </div>
        <button className="btn mt-4" disabled={busy || me?.acked} onClick={() => void act('ack_phase', { p_seq: s.room.phase_seq })}>
          {me?.acked ? '✔ Aguardando...' : '📈 Passar o tempo'}
        </button>
      </Panel>
    </div>
  )
}
