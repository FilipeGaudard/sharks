import type { Segment, Settings, Style, Tone } from './types'

export const brl = (v: number | null | undefined) =>
  v == null ? '—' : 'R$ ' + Math.round(Number(v)).toLocaleString('pt-BR')

export const brlShort = (v: number) => {
  const n = Number(v)
  const a = Math.abs(n)
  if (a >= 1e6) return `R$ ${(n / 1e6).toLocaleString('pt-BR', { maximumFractionDigits: 2 })} mi`
  if (a >= 1e3) return `R$ ${(n / 1e3).toLocaleString('pt-BR', { maximumFractionDigits: 0 })} mil`
  return brl(n)
}

export const num = (v: number) => Number(v).toLocaleString('pt-BR')

export const SEGMENTS: Record<Segment, { label: string; icon: string; color: string; desc: string }> = {
  varejo: { label: 'Varejo', icon: '🛒', color: '#ff9f43', desc: 'Lojas, mercados e marketplaces.' },
  tecnologia: { label: 'Tecnologia', icon: '💻', color: '#3aa0ff', desc: 'Apps, software e inteligência artificial.' },
  alimentacao: { label: 'Alimentação', icon: '🍔', color: '#ff5d73', desc: 'Restaurantes, bebidas e delivery.' },
  imobiliario: { label: 'Imobiliário', icon: '🏢', color: '#b06bff', desc: 'Construção, aluguel e espaços.' },
  moda: { label: 'Moda', icon: '👗', color: '#f5c542', desc: 'Roupas, calçados e acessórios.' },
  financas: { label: 'Finanças', icon: '💰', color: '#2bd97c', desc: 'Pagamentos, crédito e seguros.' },
}
export const SEGMENT_LIST = Object.keys(SEGMENTS) as Segment[]

export const DEFAULT_SETTINGS: Settings = {
  capital: 1000000, companies: 6, pitch_time: 30, question_time: 40, auction_time: 30, sim_speed: 'normal',
}

export const STATUS_LABEL: Record<string, string> = {
  lobby: 'Lobby', specialty: 'Monte seu Shark', pitch: 'Pitch', questions: 'Perguntas', exclusive: 'Oferta exclusiva',
  auction: 'Negociação', counter: 'Contraproposta', verdict: 'Veredito', portfolio: 'Carteiras', simulation: 'Simulação',
  results: 'Resultado', closed: 'Encerrada',
}

export const STYLES: Record<Style, { label: string; icon: string; desc: string; likes: string }> = {
  mentor: { label: 'Mentor', icon: '🧭', desc: 'Acolhe e orienta. Pergunta acolhedora de graça: o fundador conta mais.', likes: 'Sonhadores e desesperados gostam de você. Teimosos, não.' },
  duro: { label: 'Negociador duro', icon: '🔪', desc: 'Pressiona os números. Pergunta de pressão de graça: pode derrubar número inflado.', likes: 'Quem tem os pés no chão respeita você. Sonhadores e teimosos, não.' },
  pratico: { label: 'Mão na massa', icon: '🔧', desc: 'Quer operar junto. Suas empresas crescem um pouco mais.', likes: 'Desesperados adoram você. Teimosos não querem palpite.' },
  silencioso: { label: 'Investidor silencioso', icon: '🤫', desc: 'Dá o dinheiro e não atrapalha. Cada pergunta custa só meia ficha.', likes: 'Teimosos e vendedores preferem você. Desesperados querem mais ajuda.' },
}
export const STYLE_LIST = Object.keys(STYLES) as Style[]
export const STYLE_TONE: Record<Style, Tone> = { mentor: 'acolhedor', duro: 'pressao', pratico: 'pratico', silencioso: 'neutro' }

export const TONES: Record<Tone, { label: string; icon: string; desc: string }> = {
  neutro: { label: 'Neutro', icon: '😐', desc: 'Só o dado pedido.' },
  acolhedor: { label: 'Acolhedor', icon: '🤗', desc: 'O fundador se abre e conta mais.' },
  pressao: { label: 'De pressão', icon: '😠', desc: 'Sem enfeite. Pode desmontar número inflado, mas irrita alguns.' },
  pratico: { label: 'Prático', icon: '🛠', desc: 'Mostra o que ele faria no dia seguinte ao aporte.' },
}
export const TONE_LIST: Tone[] = ['neutro', 'acolhedor', 'pressao', 'pratico']

export const THEMES: [string, string, string][] = [
  ['vendas', '💰', 'Vendas'], ['custos', '🧾', 'Custos'], ['clientes', '🧑‍🤝‍🧑', 'Clientes'], ['caixa', '🏦', 'Caixa e dívida'],
  ['protecao', '🛡', 'Proteção'], ['time', '👥', 'Time'], ['uso', '🎯', 'Uso do dinheiro'], ['socios', '🤝', 'Sócios'], ['preco', '🏷', 'Preço'],
]

export const PRICE_TAGS: Record<string, { label: string; cls: string }> = {
  pechincha: { label: 'Pechincha', cls: 'bg-money text-ink' },
  justo: { label: 'Preço justo', cls: 'bg-sea text-ink' },
  salgado: { label: 'Salgado', cls: 'bg-gold text-ink' },
  delirante: { label: 'Delirante', cls: 'bg-danger text-ink' },
  aposta: { label: 'Aposta', cls: 'bg-[#b06bff] text-ink' },
}

export const BOT_LEVELS: Record<string, { label: string; icon: string }> = {
  facil: { label: 'Fácil', icon: '🐟' }, medio: { label: 'Médio', icon: '🦈' }, dificil: { label: 'Difícil', icon: '🐋' },
}

/** Estrelas de reputação: ★★★½☆ */
export const stars = (r: number) => '★'.repeat(Math.floor(r)) + (r % 1 >= 0.5 ? '½' : '') + '☆'.repeat(5 - Math.ceil(r))

/** Custo de uma pergunta em fichas, igual à regra do servidor. */
export const questionCost = (style: Style | null, tone: Tone) =>
  (style === 'silencioso' ? 0.5 : 1) + (tone !== 'neutro' && (!style || STYLE_TONE[style] !== tone) ? 0.5 : 0)

export const pct = (v: number | null | undefined) => v == null ? '—' : Number(v).toLocaleString('pt-BR', { maximumFractionDigits: 1 })
