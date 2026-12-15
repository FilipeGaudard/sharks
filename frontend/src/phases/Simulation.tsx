import { useEffect, useState } from 'react'
import type { PhaseProps } from '../screens/Game'
import type { Company, GameState } from '../lib/types'
import { CompanyLogo, Panel, SharkAvatar } from '../components/pixel'
import { brlShort } from '../lib/format'

const GOOD = new Set(['viral', 'contrato', 'aquisicao'])

/** Valor da fatia de um Shark numa empresa no fim do ano y (0 = antes do primeiro ano). */
function stakeAt(c: Company, y: number) {
  const share = Number(c.deal_percent ?? 0) / 100
  if (!c.sim) return 0
  if (y <= 0) return c.sim.start_value * share
  const pts = c.sim.timeline.filter((p) => p.year <= y)
  const last = pts.at(-1)
  const dividends = pts.reduce((a, p) => a + p.dividends, 0)
  return (last ? last.value : c.sim.start_value) * share + dividends
}

/** Patrimônio aproximado no ano y: caixa rendendo 6% ao ano mais as fatias. */
export function patrimonyAt(s: GameState, playerId: string, y: number) {
  const p = s.players.find((x) => x.id === playerId)
  const stakes = s.companies.filter((c) => c.winner_id === playerId).reduce((a, c) => a + stakeAt(c, y), 0)
  return Number(p?.cash ?? 0) * Math.pow(1.06, y) + stakes
}

export function SimulationPhase({ s, now }: PhaseProps) {
  const start = Date.parse(s.room.phase_started_at || '')
  const end = Date.parse(s.room.phase_deadline || '')
  const [t, setT] = useState(now())
  useEffect(() => { const i = setInterval(() => setT(now()), 200); return () => clearInterval(i) }, [now])
  const progress = Math.max(0, Math.min(1, (t - start) / Math.max(1, (end - start) * 0.9)))
  const y = Math.min(4, Math.floor(progress * 5))
  const ranking = [...s.players].sort((a, b) => patrimonyAt(s, b.id, y) - patrimonyAt(s, a.id, y))

  return (
    <div className="space-y-3">
      <Panel title={`📈 O tempo passa — ${y === 0 ? 'os Sharks assinam os contratos' : `fim do ano ${y}`}`}>
        <div className="flex gap-1 mb-3">
          {[1, 2, 3, 4].map((k) => <div key={k} className={`h-4 flex-1 ${k <= y ? 'bg-money' : 'bg-ink'}`} />)}
        </div>
        <ul className="space-y-1">
          {ranking.map((p, i) => (
            <li key={p.id} className="flex items-center gap-2 bg-ink/50 p-1">
              <span className="font-pixel text-[10px] w-6 text-gold">{i + 1}º</span>
              <SharkAvatar skin={p.avatar} size={30} />
              <span className="flex-1 truncate">{p.is_bot && '🤖 '}{p.nickname}</span>
              <span className="text-2xl text-money">{brlShort(patrimonyAt(s, p.id, y))}</span>
            </li>
          ))}
        </ul>
      </Panel>
      <Panel title="Empresas">
        <ul className="space-y-2">
          {s.companies.map((c) => {
            const owner = s.players.find((p) => p.id === c.winner_id)
            const pts = c.sim?.timeline.filter((p) => p.year <= y) ?? []
            const last = pts.at(-1)
            const dead = last?.event === 'falencia'
            return (
              <li key={c.idx} className="bg-ink/50 p-2">
                <div className="flex items-center gap-2">
                  <CompanyLogo seed={c.logo_seed} color={c.logo_color} size={28} />
                  <span className="flex-1 truncate">{c.name} <span className="text-muted text-lg">· {owner ? owner.nickname : 'sem sócio'}</span></span>
                  <span className={`text-xl ${dead ? 'text-danger' : 'text-gold'}`}>{dead ? '☠ faliu' : brlShort(last ? last.value : c.sim?.start_value ?? 0)}</span>
                </div>
                {pts.filter((p) => p.text).map((p) => (
                  <div key={p.year} className={`text-lg ${GOOD.has(p.event || '') ? 'text-money' : 'text-danger'}`}>Ano {p.year}: {p.text}</div>
                ))}
              </li>
            )
          })}
        </ul>
      </Panel>
    </div>
  )
}
