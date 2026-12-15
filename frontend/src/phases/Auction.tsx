import { useEffect, useState } from 'react'
import type { PhaseProps } from '../screens/Game'
import type { Company, GameState } from '../lib/types'
import { Panel, SharkAvatar } from '../components/pixel'
import { CompanyCard, Twists } from '../components/CompanyCard'
import { QuestionLog } from './Questions'
import { Stage } from './Pitch'
import { brl, pct, SEGMENTS, STYLES, stars } from '../lib/format'
import { play } from '../lib/sound'

const pre = (amount: number, percent: number) => (amount * 100) / percent - amount

/** Formulário de oferta: dinheiro e participação, com o valuation calculado na hora. */
function OfferForm({ c, cash, initial, children }: { c: Company; cash: number; initial?: { amount: number; percent: number }; children: (amount: number, percent: number, ok: boolean) => React.ReactNode }) {
  const [amount, setAmount] = useState(initial?.amount ?? Math.min(c.ask_amount, cash))
  const [percent, setPercent] = useState(initial?.percent ?? c.ask_percent)
  useEffect(() => { if (initial) { setAmount(initial.amount); setPercent(initial.percent) } }, [initial?.amount, initial?.percent])
  const ok = amount >= 1000 && amount <= cash && percent >= 1 && percent <= 80
  const v = ok ? pre(amount, percent) : 0
  const vsAsk = c.pre_money ? Math.round((v / c.pre_money) * 100) : 0
  return (
    <div>
      <div className="grid sm:grid-cols-2 gap-4">
        <label>
          <span className="label">Você investe (tem {brl(cash)})</span>
          <input className="input" type="number" min={1000} max={cash} step={1000} value={amount} onChange={(e) => setAmount(Number(e.target.value))} />
          <input type="range" min={1000} max={Math.max(1000, cash)} step={1000} value={amount} onChange={(e) => setAmount(Number(e.target.value))} />
        </label>
        <label>
          <span className="label">Em troca de (% da empresa)</span>
          <input className="input" type="number" min={1} max={80} step={0.5} value={percent} onChange={(e) => setPercent(Number(e.target.value))} />
          <input type="range" min={1} max={80} step={0.5} value={percent} onChange={(e) => setPercent(Number(e.target.value))} />
        </label>
      </div>
      <div className="bg-ink/70 p-2 my-3 text-xl leading-tight">
        {ok ? (
          <>
            Sua oferta diz que a empresa vale <b className="text-gold">{brl(v)}</b> hoje: <b className={vsAsk >= 90 ? 'text-money' : vsAsk >= 60 ? 'text-gold' : 'text-danger'}>{vsAsk}%</b> do que o fundador pediu.
            {amount < c.ask_amount && <div className="text-danger text-lg">Ele pediu {brl(c.ask_amount)}. Oferecer menos dinheiro pesa contra você.</div>}
            {c.min_valuation > 0 && v < c.min_valuation && <div className="text-danger text-lg">Abaixo da outra proposta ({brl(c.min_valuation)}): será recusada.</div>}
          </>
        ) : <span className="text-danger">Oferta inválida: confira o saldo e a participação (1% a 80%).</span>}
      </div>
      <div className="flex flex-wrap gap-2">{children(amount, percent, ok)}</div>
    </div>
  )
}

function Table({ s, c }: { s: GameState; c: Company }) {
  const lines = s.room.reply?.lines ?? []
  return (
    <ul className="space-y-1">
      {s.players.filter((p) => !p.left).map((p) => {
        const o = s.offers.find((x) => x.player_id === p.id)
        const r = lines.find((l) => l.player_id === p.id)
        return (
          <li key={p.id} className={`flex flex-wrap items-center gap-2 p-1 ${p.id === s.me ? 'bg-panel2' : ''}`}>
            <SharkAvatar skin={p.avatar} size={30} />
            <div className="min-w-0 flex-1">
              <div className="truncate">{p.is_bot && '🤖 '}{p.nickname}{p.id === s.me && ' (você)'}</div>
              <div className="text-base text-muted">
                {p.specialty && SEGMENTS[p.specialty].icon} {p.style && STYLES[p.style].icon} <span className="text-gold">{stars(p.reputation)}</span>
                {p.specialty === c.segment && <span className="text-money"> · especialista</span>}
              </div>
            </div>
            <div className="text-right text-lg leading-tight">
              {o?.out ? <span className="text-danger">🙅 fora</span>
                : o?.amount ? <span className="text-money">{brl(o.amount)} por {pct(o.percent)}%</span>
                : <span className="text-muted">sem oferta</span>}
              {s.room.status === 'auction' && !o?.out && <div className="text-base text-muted">{o?.acted ? '✔ jogou' : '⏳ pensando'}</div>}
              {r?.kind === 'counter' && <div className="text-gold text-base">🔁 fundador pede {brl(r.amount)} por {pct(r.percent)}%</div>}
              {r?.kind === 'low' && <div className="text-danger text-base">"baixa demais"</div>}
              {r?.kind === 'blocked' && <div className="text-danger text-base">💔 fundador não quer conversa</div>}
              {r?.kind === 'min' && <div className="text-danger text-base">abaixo da outra proposta</div>}
            </div>
          </li>
        )
      })}
    </ul>
  )
}

export function AuctionPhase({ s, act, busy }: PhaseProps) {
  const c = s.companies[s.room.current_idx]
  const me = s.players.find((p) => p.id === s.me)
  if (!c || !me) return null
  const st = s.room.status
  const mine = s.offers.find((o) => o.player_id === s.me)
  const reply = s.room.reply?.lines?.find((l) => l.player_id === s.me)
  const offer = (action: string, amount = 0, percent = 0) => { play(action === 'out' ? 'click' : 'coin'); void act('place_offer', { p_action: action, p_amount: amount, p_percent: percent }) }
  const exclusive = s.players.find((p) => p.id === s.room.exclusive_id)

  let bubble = 'Estou ouvindo, Sharks.'
  if (st === 'exclusive') bubble = `${exclusive?.nickname}, quero ouvir você primeiro. Qual é a sua oferta?`
  else if (st === 'counter') bubble = `${s.room.counter?.nickname}, minha última palavra: ${brl(s.room.counter?.amount)} por ${pct(s.room.counter?.percent)}%.`
  else if (reply?.kind === 'counter') bubble = `${me.nickname}, eu fecho por ${brl(reply.amount)} em troca de ${pct(reply.percent)}%.`
  else if (reply?.kind === 'low') bubble = `${me.nickname}, sua oferta está baixa demais para mim.`
  else if (reply?.kind === 'blocked') bubble = 'Depois daquela pergunta, prefiro falar com os outros.'
  else if (s.room.round > 1) bubble = 'Ainda não chegamos lá. Quem melhora?'

  return (
    <div className="space-y-3">
      <Panel className="!p-0 overflow-hidden"><Stage c={c}><div className="bubble text-xl leading-tight">{bubble}</div></Stage></Panel>
      <Twists c={c} />

      {st === 'exclusive' && (
        <Panel title="🤝 Oferta exclusiva">
          {s.room.exclusive_id === s.me ? (
            <>
              <p className="text-xl text-muted mb-3">Só você pode ofertar agora. Se o fundador gostar, a empresa é sua antes de os outros falarem.</p>
              <OfferForm c={c} cash={me.cash}>
                {(a, p, ok) => (<>
                  <button className="btn btn-gold" disabled={busy || !ok} onClick={() => offer('offer', a, p)}>✉ Fazer a oferta exclusiva</button>
                  <button className="btn btn-ghost" disabled={busy} onClick={() => offer('out')}>Abrir mão</button>
                </>)}
              </OfferForm>
            </>
          ) : <p className="text-xl text-muted">O fundador quis ouvir <b className="text-gold">{exclusive?.nickname}</b> primeiro. Aguarde a resposta.</p>}
        </Panel>
      )}

      {st === 'counter' && (
        <Panel title="🔁 Contraproposta final">
          {s.room.counter?.player_id === s.me ? (
            <>
              <p className="text-2xl mb-3">O fundador pede <b className="text-money">{brl(s.room.counter.amount)}</b> por <b className="text-gold">{pct(s.room.counter.percent)}%</b>.</p>
              <p className="text-lg text-muted mb-3">Recusar custa meia estrela de reputação.</p>
              <div className="flex gap-2">
                <button className="btn" disabled={busy || me.cash < s.room.counter.amount} onClick={() => { play('deal'); void act('respond_counter', { p_accept: true }) }}>🤝 Aceitar</button>
                <button className="btn btn-red" disabled={busy} onClick={() => void act('respond_counter', { p_accept: false })}>Recusar</button>
              </div>
            </>
          ) : <p className="text-xl text-muted">O fundador fez a última proposta a <b className="text-gold">{s.room.counter?.nickname}</b>. Se ele recusar, o próximo da fila é consultado.</p>}
        </Panel>
      )}

      {st === 'auction' && (
        <Panel title={`💰 Negociação — rodada ${s.room.round} de ${c.rounds}`}>
          {mine?.out ? (
            <p className="text-xl text-muted">Você saiu desta negociação.</p>
          ) : mine?.acted ? (
            <p className="text-xl text-muted">Jogada feita{mine.amount ? <>: <b className="text-money">{brl(mine.amount)} por {pct(mine.percent)}%</b></> : ''}. As ofertas são reveladas quando todos jogarem.</p>
          ) : (
            <>
              <p className="text-lg text-muted mb-3">
                Todos jogam ao mesmo tempo; as ofertas aparecem no fim da rodada. O fundador escolhe por preço, simpatia e segmento.
                {s.room.round >= c.rounds && <b className="text-gold"> Esta é a última rodada.</b>}
              </p>
              <OfferForm c={c} cash={me.cash} initial={reply?.kind === 'counter' && reply.amount && reply.percent ? { amount: reply.amount, percent: reply.percent } : mine?.amount && mine.percent ? { amount: mine.amount, percent: mine.percent } : undefined}>
                {(a, p, ok) => (<>
                  <button className="btn" disabled={busy || !ok} onClick={() => offer('offer', a, p)}>✉ {mine?.amount ? 'Enviar nova oferta' : 'Enviar oferta'}</button>
                  {mine?.amount ? <button className="btn btn-blue" disabled={busy} onClick={() => offer('keep')}>✋ Manter a minha</button> : null}
                  {s.room.round === 1 && c.rounds > 1 && !mine?.waited && <button className="btn btn-ghost" disabled={busy} onClick={() => offer('wait')}>⏳ Esperar para ver</button>}
                  <button className="btn btn-red" disabled={busy} onClick={() => { if (confirm('Sair desta negociação? Não dá para voltar.')) offer('out') }}>🙅 Estou fora</button>
                </>)}
              </OfferForm>
            </>
          )}
        </Panel>
      )}

      <Panel title="A mesa"><Table s={s} c={c} /></Panel>
      <Panel title="O que já foi dito"><QuestionLog s={s} idx={c.idx} /></Panel>
      <Panel><CompanyCard c={c} compact /></Panel>
    </div>
  )
}
