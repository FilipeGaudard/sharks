import { useState } from 'react'
import type { Company } from '../lib/types'
import { brl, brlShort, pct, PRICE_TAGS, SEGMENTS } from '../lib/format'
import { CompanyLogo } from './pixel'

export function CompanyHeader({ c, small }: { c: Company; small?: boolean }) {
  const seg = SEGMENTS[c.segment]
  return (
    <div className="flex items-center gap-3">
      <CompanyLogo seed={c.logo_seed} color={c.logo_color} size={small ? 36 : 56} />
      <div className="min-w-0">
        <div className={`font-pixel ${small ? 'text-[10px]' : 'text-sm'} text-white truncate`}>{c.name}</div>
        <div className="text-lg" style={{ color: seg.color }}>{seg.icon} {seg.label} · {c.stage_label} · {c.city}</div>
      </div>
    </div>
  )
}

/** Medidor da ficha: um ícone, um número grande e uma leitura em uma palavra. */
function Gauge({ icon, label, value, read, tone, fill }: { icon: string; label: string; value: string; read: string; tone: 'good' | 'mid' | 'bad'; fill: number }) {
  const color = tone === 'good' ? 'bg-money' : tone === 'bad' ? 'bg-danger' : 'bg-gold'
  const text = tone === 'good' ? 'text-money' : tone === 'bad' ? 'text-danger' : 'text-gold'
  return (
    <div className="bg-ink/70 px-3 py-2">
      <div className="label !mb-1">{icon} {label}</div>
      <div className="text-2xl leading-none text-white">{value}</div>
      <div className="h-2 bg-ink my-1"><div className={`h-2 ${color}`} style={{ width: `${Math.max(4, Math.min(100, fill))}%` }} /></div>
      <div className={`text-base leading-none ${text}`}>{read}</div>
    </div>
  )
}

const mult = (v: number) => v.toLocaleString('pt-BR', { maximumFractionDigits: 1 })

export function CompanyCard({ c, compact }: { c: Company; compact?: boolean }) {
  const [full, setFull] = useState(false)
  const margin = c.revenue ? Math.round((c.ebitda / c.revenue) * 100) : 0
  const netDebt = c.debt - c.cash
  const debtRatio = c.revenue ? netDebt / c.revenue : 0
  const tag = PRICE_TAGS[c.price_tag]
  const cost = Math.round(c.revenue * (1 - c.gross_margin / 100))
  const gross = c.revenue - cost
  return (
    <div className="space-y-3">
      <CompanyHeader c={c} />
      {!compact && <p className="text-xl text-muted leading-tight">{c.story}</p>}
      {c.unmasked && <div className="bg-danger/20 text-danger px-2 py-1 text-lg">🎭 Números corrigidos: o fundador tinha inflado as vendas.</div>}
      <div className="grid grid-cols-2 sm:grid-cols-5 gap-1">
        <Gauge icon="💰" label="Vendas no ano" value={brlShort(c.revenue)} fill={50}
          read={c.stage === 'ideia' ? 'quase nada ainda' : 'últimos 12 meses'} tone="mid" />
        <Gauge icon="📈" label="Ritmo" value={`${c.growth > 0 ? '+' : ''}${c.growth}%`} fill={c.growth * 1.5}
          read={c.growth < 0 ? 'caindo' : c.growth < 15 ? 'andando' : c.growth < 40 ? 'correndo' : 'voando'}
          tone={c.growth < 0 ? 'bad' : c.growth < 15 ? 'mid' : 'good'} />
        <Gauge icon="🥧" label="Sobra" value={`${margin}%`} fill={Math.abs(margin) * 3}
          read={margin >= 0 ? `de cada R$ 100, sobram ${margin}` : `de cada R$ 100, queima ${-margin}`}
          tone={margin >= 10 ? 'good' : margin < 0 ? 'bad' : 'mid'} />
        <Gauge icon="🏦" label="Dívida" value={c.debt ? brlShort(c.debt) : 'zero'} fill={debtRatio * 150}
          read={netDebt <= 0 ? 'tem mais caixa que dívida' : debtRatio < 0.15 ? 'leve' : debtRatio < 0.4 ? 'média' : 'pesada'}
          tone={netDebt <= 0 || debtRatio < 0.15 ? 'good' : debtRatio < 0.4 ? 'mid' : 'bad'} />
        <Gauge icon="⛽" label="Fôlego" value={c.runway < 0 ? 'cheio' : `${c.runway} meses`} fill={c.runway < 0 ? 100 : c.runway * 7}
          read={c.runway < 0 ? 'a operação se paga' : c.runway < 6 ? 'no fim do tanque' : c.runway < 12 ? 'dá para um tempo' : 'folgado'}
          tone={c.runway < 0 || c.runway >= 12 ? 'good' : c.runway < 6 ? 'bad' : 'mid'} />
      </div>

      <div className="bg-ink/70 p-3 flex flex-wrap items-center gap-x-5 gap-y-2">
        <div>
          <div className="label !mb-1">Pede</div>
          <div className="text-3xl leading-none text-gold">{brl(c.ask_amount)} <span className="text-white">por</span> {pct(c.ask_percent)}%</div>
        </div>
        <div className="text-lg leading-tight">
          <div>Vale hoje, segundo o fundador: <b className="text-gold">{brl(c.pre_money)}</b></div>
          <div className="text-muted">Depois do aporte: {brl(c.valuation)}</div>
        </div>
        <div className="flex-1" />
        <div className="text-right">
          <span className={`font-pixel text-[10px] px-2 py-1 inline-block ${tag.cls}`}>🏷 {tag.label}</span>
          <div className="text-base text-muted mt-1">
            pede {mult(c.multiple)}× {c.multiple_kind === 'lucro' ? 'o lucro' : 'a receita'}
            {c.price_tag !== 'aposta' && <> · setor: {mult(c.multiple_lo)} a {mult(c.multiple_hi)}×</>}
          </div>
        </div>
      </div>

      {c.min_valuation > 0 && <div className="bg-gold/20 text-gold px-2 py-1 text-lg">📨 Há outra proposta: nada abaixo de {brl(c.min_valuation)} de valuation.</div>}

      <button className="btn btn-sm btn-ghost" onClick={() => setFull(!full)}>{full ? '▲ Fechar extrato' : '▼ Ver extrato do ano'}</button>
      {full && (
        <div className="bg-ink/70 p-3 text-xl leading-snug">
          <Line label="Entrou de vendas" v={c.revenue} />
          <Line label="Saiu para fazer o produto" v={-cost} />
          <Line label={`Sobrou (${c.gross_margin}% de margem bruta)`} v={gross} strong />
          <Line label="Saiu em despesas (equipe, marketing, aluguel)" v={c.ebitda - gross} />
          <Line label="Resultado da operação" v={c.ebitda} strong />
          <Line label="Juros e imposto" v={c.net_income - c.ebitda} />
          <Line label="Lucro do ano" v={c.net_income} strong />
          <div className="border-t border-line mt-2 pt-2 text-muted">No banco: {brl(c.cash)} em caixa e {brl(c.debt)} de dívida.</div>
        </div>
      )}
    </div>
  )
}

function Line({ label, v, strong }: { label: string; v: number; strong?: boolean }) {
  return (
    <div className={`flex justify-between gap-3 ${strong ? 'border-t border-line font-bold' : ''}`}>
      <span className={strong ? 'text-white' : 'text-muted'}>{strong ? '=' : v < 0 ? '−' : '+'} {label}</span>
      <span className={v < 0 ? 'text-danger' : strong ? 'text-money' : 'text-white'}>{brl(Math.abs(v))}{v < 0 && strong ? ' de prejuízo' : ''}</span>
    </div>
  )
}

export function Twists({ c }: { c: Company }) {
  if (!c.twists?.length) return null
  return (
    <div className="space-y-1">
      {c.twists.map((t, i) => <div key={i} className="panel !bg-gold/20 px-3 py-2 text-xl anim-pop">{t.text}</div>)}
    </div>
  )
}
