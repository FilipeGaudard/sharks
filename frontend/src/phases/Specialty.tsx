import type { PhaseProps } from '../screens/Game'
import { Panel, SharkAvatar } from '../components/pixel'
import { SEGMENTS, SEGMENT_LIST, STYLES, STYLE_LIST } from '../lib/format'
import { play } from '../lib/sound'

export function SpecialtyPhase({ s, act, busy }: PhaseProps) {
  const me = s.players.find((p) => p.id === s.me)
  return (
    <div className="space-y-3">
      <Panel title="1. Sua especialidade">
        <p className="text-xl text-muted mb-4">
          Fundadores do seu segmento preferem você: sua oferta vale <b className="text-gold">10% a mais</b> para eles, e a empresa
          cresce mais com você de sócio. Cada especialidade só pode ter um Shark.
        </p>
        <div className="grid grid-cols-2 sm:grid-cols-3 gap-3">
          {SEGMENT_LIST.map((k) => {
            const seg = SEGMENTS[k]
            const owner = s.players.find((p) => p.specialty === k)
            const mine = owner?.id === s.me
            return (
              <button key={k} disabled={busy || !!owner || !!me?.specialty}
                onClick={() => { play('coin'); void act('choose_specialty', { p_specialty: k }) }}
                className={`panel text-left p-3 transition ${mine ? '!bg-gold/25' : owner ? 'opacity-60' : 'hover:!bg-panel2 cursor-pointer'} disabled:cursor-default`}>
                <div className="text-4xl">{seg.icon}</div>
                <div className="font-pixel text-[11px] my-2" style={{ color: seg.color }}>{seg.label}</div>
                <div className="text-lg text-muted leading-tight">{seg.desc}</div>
                {owner && (
                  <div className="flex items-center gap-2 mt-2">
                    <SharkAvatar skin={owner.avatar} size={28} />
                    <span className={mine ? 'text-gold' : ''}>{mine ? 'Você' : owner.nickname}</span>
                  </div>
                )}
              </button>
            )
          })}
        </div>
      </Panel>
      <Panel title="2. Seu estilo">
        <p className="text-xl text-muted mb-4">
          O estilo define como você pergunta e com que tipo de fundador você se dá bem. Pode repetir entre os Sharks.
        </p>
        <div className="grid sm:grid-cols-2 gap-3">
          {STYLE_LIST.map((k) => {
            const st = STYLES[k]
            const mine = me?.style === k
            return (
              <button key={k} disabled={busy || !!me?.style}
                onClick={() => { play('coin'); void act('choose_specialty', { p_style: k }) }}
                className={`panel text-left p-3 transition ${mine ? '!bg-gold/25' : me?.style ? 'opacity-60' : 'hover:!bg-panel2 cursor-pointer'} disabled:cursor-default`}>
                <div className="flex items-center gap-2"><span className="text-3xl">{st.icon}</span><span className="font-pixel text-[11px] text-gold">{st.label}</span></div>
                <div className="text-lg leading-tight mt-2">{st.desc}</div>
                <div className="text-lg text-muted leading-tight mt-1">{st.likes}</div>
              </button>
            )
          })}
        </div>
        <p className="text-muted mt-3">Quem não escolher a tempo recebe especialidade e estilo por sorteio.</p>
      </Panel>
    </div>
  )
}
