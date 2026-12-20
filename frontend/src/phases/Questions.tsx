import { useState } from 'react'
import type { PhaseProps } from '../screens/Game'
import type { GameState, Tone } from '../lib/types'
import { Panel, SharkAvatar } from '../components/pixel'
import { CompanyCard, Twists } from '../components/CompanyCard'
import { Stage } from './Pitch'
import { questionCost, STYLE_TONE, THEMES, TONES, TONE_LIST } from '../lib/format'
import { play } from '../lib/sound'

const fichas = (n: number) => n.toLocaleString('pt-BR', { maximumFractionDigits: 1 })

export function QuestionLog({ s, idx }: { s: GameState; idx: number }) {
  const qs = s.questions.filter((q) => q.company_idx === idx)
  if (!qs.length) return <p className="text-muted text-xl">Ninguém perguntou nada ainda.</p>
  return (
    <ul className="space-y-2">
      {qs.map((q) => {
        const p = s.players.find((x) => x.id === q.player_id)
        return (
          <li key={q.seq} className="bg-ink/60 p-2">
            <div className="flex items-center gap-2 text-lg">
              <SharkAvatar skin={p?.avatar ?? 0} size={24} />
              <b className={q.player_id === s.me ? 'text-gold' : ''}>{p?.nickname}</b>
              <span className="text-muted">{TONES[q.tone].icon} {q.question}</span>
            </div>
            <div className="text-xl leading-tight mt-1">💬 {q.answer}</div>
          </li>
        )
      })}
    </ul>
  )
}

export function QuestionsPhase({ s, act, busy }: PhaseProps) {
  const c = s.companies[s.room.current_idx]
  const me = s.players.find((p) => p.id === s.me)
  const [tone, setTone] = useState<Tone>(me?.style ? STYLE_TONE[me.style] : 'neutro')
  if (!c || !me) return null
  const mine = s.questions.filter((q) => q.company_idx === c.idx && q.player_id === s.me).length
  const asked = new Set(s.questions.filter((q) => q.company_idx === c.idx).map((q) => q.theme))
  const passed = s.room.passed.includes(s.me)
  const cost = questionCost(me.style, tone)
  const canAsk = !passed && mine < 3 && me.tokens >= cost
  const last = s.questions.filter((q) => q.company_idx === c.idx).at(-1)
  return (
    <div className="space-y-3">
      <Panel className="!p-0 overflow-hidden">
        <Stage c={c}>
          <div className="bubble text-xl leading-tight">{last ? last.answer : 'Podem perguntar, Sharks. Não tenho nada a esconder.'}</div>
        </Stage>
      </Panel>
      <Twists c={c} />
      <Panel title={`❓ Perguntas — você tem ${fichas(me.tokens)} ficha(s) para a partida inteira`}>
        {passed ? (
          <p className="text-xl text-muted">Você encerrou suas perguntas. Aguardando os outros Sharks...</p>
        ) : (
          <>
            <div className="label">Tom da pergunta</div>
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 mb-3">
              {TONE_LIST.map((t) => {
                const free = questionCost(me.style, t) === questionCost(me.style, 'neutro')
                return (
                  <button key={t} className={`btn btn-sm ${tone === t ? 'btn-gold' : 'btn-ghost'} !text-left`} title={TONES[t].desc} onClick={() => { play('click'); setTone(t) }}>
                    {TONES[t].icon} {TONES[t].label}{!free && ' (+½)'}
                  </button>
                )
              })}
            </div>
            <p className="text-lg text-muted mb-3">{TONES[tone].desc} Custa <b className="text-gold">{fichas(cost)}</b> ficha(s). Você fez {mine}/3 perguntas a esta empresa.</p>
            <div className="label">Tema</div>
            <div className="grid grid-cols-3 gap-2">
              {THEMES.map(([key, icon, label]) => (
                <button key={key} className="btn btn-sm btn-blue" disabled={busy || !canAsk || asked.has(key)}
                  onClick={() => { play('coin'); void act('ask_question', { p_theme: key, p_tone: tone }) }}>
                  {icon} {label}{asked.has(key) && ' ✔'}
                </button>
              ))}
            </div>
            <button className="btn mt-4" disabled={busy} onClick={() => void act('pass_questions')}>Chega de perguntas, vamos negociar ▶</button>
          </>
        )}
      </Panel>
      <Panel title="O que já foi dito"><QuestionLog s={s} idx={c.idx} /></Panel>
      <Panel><CompanyCard c={c} compact /></Panel>
    </div>
  )
}
