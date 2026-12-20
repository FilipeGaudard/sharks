import type { PhaseProps } from '../screens/Game'
import { CompanyLogo, Panel, SharkAvatar } from '../components/pixel'
import { brl, pct, stars } from '../lib/format'

export function ResultsPhase({ s, act, busy, isLeader }: PhaseProps) {
  const rows = [...s.results].sort((a, b) => b.final - a.final).map((w) => ({ w, p: s.players.find((x) => x.id === w.player_id) }))
  const top = rows[0]
  const benchmark = top?.w.benchmark ?? 0
  return (
    <div className="space-y-3">
      {top && (
        <Panel className="text-center anim-pop">
          <div className="font-pixel text-[11px] text-muted">🏆 SHARK VENCEDOR</div>
          <SharkAvatar skin={top.p?.avatar ?? 0} size={128} className="anim-bob mx-auto my-3" />
          <div className="font-pixel text-2xl text-gold">{top.p?.is_bot && '🤖 '}{top.p?.nickname}</div>
          <div className="text-3xl text-money mt-2">{brl(top.w.final)}</div>
          <div className={`text-xl ${top.w.final >= benchmark ? 'text-money' : 'text-danger'}`}>
            {top.w.final >= benchmark ? 'Ganhou do dinheiro parado' : 'Nem o vencedor ganhou do dinheiro parado'} ({brl(benchmark)})
          </div>
        </Panel>
      )}

      <Panel title="Ranking final">
        <p className="text-lg text-muted mb-2">
          Patrimônio = dinheiro de verdade + 75% do que ainda é papel. Quem deixasse todo o capital parado terminaria com <b className="text-gold">{brl(benchmark)}</b>.
        </p>
        <div className="overflow-x-auto">
          <table className="w-full text-xl">
            <thead>
              <tr className="text-muted text-left text-lg"><th>#</th><th>Shark</th><th>Investiu</th><th>Dinheiro de verdade</th><th>No papel</th><th>Patrimônio</th><th>Contra o parado</th></tr>
            </thead>
            <tbody>
              {rows.map(({ w, p }, i) => (
                <tr key={w.player_id} className={`border-t border-line ${w.player_id === s.me ? 'bg-panel2' : ''}`}>
                  <td className="font-pixel text-[10px] text-gold py-2">{i + 1}º</td>
                  <td><div className="flex items-center gap-2"><SharkAvatar skin={p?.avatar ?? 0} size={28} />{p?.is_bot && '🤖 '}{p?.nickname} <span className="text-gold text-base">{stars(p?.reputation ?? 3)}</span></div></td>
                  <td>{brl(w.invested)}</td>
                  <td title={`Sobrou ${brl(w.cash_left)} + rendimento ${brl(w.idle_yield)} + dividendos ${brl(w.dividends)} + vendas ${brl(w.exits)}`}>{brl(w.realized)}</td>
                  <td>{brl(w.paper)}</td>
                  <td className="text-gold">{brl(w.final)}</td>
                  <td className={w.final >= w.benchmark ? 'text-money' : 'text-danger'}>{w.final >= w.benchmark ? '+' : '−'}{brl(Math.abs(w.final - w.benchmark))}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Panel>

      <Panel title="O que aconteceu com cada empresa">
        <div className="overflow-x-auto">
          <table className="w-full text-lg">
            <thead><tr className="text-muted text-left"><th>Empresa</th><th>Sócio</th><th>Investiu</th><th>Fatia vale</th><th>Dividendos</th><th>Resultado</th><th>Desfecho</th></tr></thead>
            <tbody>
              {s.companies.map((c) => {
                const owner = s.players.find((p) => p.id === c.winner_id)
                const profit = c.sim?.profit
                const outcome = c.sim?.outcome === 'falencia' ? '☠️ Faliu' : c.sim?.outcome === 'aquisicao' ? '🏦 Vendida com prêmio'
                  : (c.sim && c.sim.final_value >= c.sim.start_value ? '📈 Cresceu' : '📉 Encolheu')
                return (
                  <tr key={c.idx} className="border-t border-line">
                    <td className="py-1"><div className="flex items-center gap-1"><CompanyLogo seed={c.logo_seed} color={c.logo_color} size={22} />{c.name}{c.unmasked && ' 🎭'}</div></td>
                    <td>{owner ? `${owner.nickname} (${pct(c.deal_percent)}%)` : '—'}</td>
                    <td>{owner ? brl(c.deal_amount) : '—'}</td>
                    <td>{owner ? brl(c.sim?.stake_value) : '—'}</td>
                    <td>{owner ? brl(c.sim?.dividends) : '—'}</td>
                    <td className={profit == null ? '' : profit >= 0 ? 'text-money' : 'text-danger'}>{profit == null ? '—' : `${profit >= 0 ? '+' : '−'}${brl(Math.abs(profit))}`}</td>
                    <td>{outcome}</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      </Panel>

      <div className="flex flex-wrap gap-3 justify-center">
        {isLeader && <button className="btn btn-gold btn-lg" disabled={busy} onClick={() => void act('play_again')}>🔄 Jogar de novo</button>}
        <a href="#/" className="btn btn-ghost btn-lg">Início</a>
      </div>
    </div>
  )
}
