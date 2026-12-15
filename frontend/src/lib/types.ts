export type Segment = 'varejo' | 'tecnologia' | 'alimentacao' | 'imobiliario' | 'moda' | 'financas'
export type Style = 'mentor' | 'duro' | 'pratico' | 'silencioso'
export type Tone = 'acolhedor' | 'pressao' | 'pratico' | 'neutro'
export type Stage = 'ideia' | 'tracao' | 'crescimento' | 'lucrativa' | 'apuros'
export type BotLevel = 'facil' | 'medio' | 'dificil'
export type Status =
  | 'lobby' | 'specialty' | 'pitch' | 'questions' | 'exclusive' | 'auction' | 'counter'
  | 'verdict' | 'portfolio' | 'simulation' | 'results' | 'closed'

export interface Settings {
  capital: number
  companies: number
  pitch_time: number
  question_time: number
  auction_time: number
  sim_speed: 'lenta' | 'normal' | 'rapida'
}

export interface ReplyLine { player_id: string; kind: 'counter' | 'low' | 'blocked' | 'min'; amount?: number; percent?: number }

export interface Room {
  id: string
  code: string
  name: string
  is_public: boolean
  max_players: 4 | 5
  settings: Settings
  status: Status
  leader_id: string
  current_idx: number
  /** rodada atual da negociação */
  round: number
  /** quem já encerrou as perguntas nesta empresa */
  passed: string[]
  /** reação do fundador à rodada anterior */
  reply: null | { round: number; lines: ReplyLine[] | null }
  counter: null | { player_id: string; nickname: string; amount: number; percent: number }
  verdict: null | { result: 'deal' | 'none'; player_id?: string; nickname?: string; amount?: number; percent?: number; note: string }
  exclusive_id: string
  phase_seq: number
  phase_started_at: string | null
  phase_deadline: string | null
  total_companies: number
}

export interface Player {
  id: string
  nickname: string
  avatar: number
  seat: number
  is_ready: boolean
  specialty: Segment | null
  style: Style | null
  reputation: number
  tokens: number
  cash: number
  online: boolean
  acked: boolean
  left: boolean
  is_bot?: boolean
  bot_style?: 'cauteloso' | 'equilibrado' | 'agressivo'
  bot_level?: BotLevel
}

export interface Twist { kind: string; text: string; player_id: string }
export interface YearPoint { year: number; revenue: number; ebitda: number; cash: number; value: number; dividends: number; event: string | null; text: string | null; change: number }

export interface Company {
  idx: number
  name: string
  segment: Segment
  segment_label: string
  founder: string
  founder_avatar: number
  city: string
  product: string
  story: string
  pitch: string
  stage: Stage
  stage_label: string
  revenue: number
  gross_margin: number
  ebitda: number
  net_income: number
  growth: number
  cash: number
  debt: number
  /** meses de caixa; -1 = a empresa gera caixa */
  runway: number
  ask_amount: number
  ask_percent: number
  /** pós-aporte */
  valuation: number
  pre_money: number
  multiple: number
  multiple_kind: 'receita' | 'lucro'
  multiple_lo: number
  multiple_hi: number
  price_tag: 'pechincha' | 'justo' | 'salgado' | 'delirante' | 'aposta'
  logo_color: string
  logo_seed: number
  rounds: number
  min_valuation: number
  twists: Twist[]
  unmasked: boolean
  status: 'pending' | 'sold' | 'unsold'
  winner_id: string | null
  deal_amount: number | null
  deal_percent: number | null
  sim: null | {
    start_value: number; final_value: number; timeline: YearPoint[]; outcome: 'normal' | 'falencia' | 'aquisicao'
    specialist: boolean; stake_value: number | null; dividends: number | null; profit: number | null
  }
}

export interface Question {
  company_idx: number
  player_id: string
  seq: number
  theme: string
  theme_label: string
  tone: Tone
  question: string
  answer: string
  twist?: string
}

export interface Offer { player_id: string; company_idx: number; acted: boolean; out: boolean; waited: boolean; amount: number | null; percent: number | null }
export interface Worth {
  player_id: string; initial: number; invested: number; cash_left: number; idle_yield: number; dividends: number
  exits: number; paper: number; realized: number; final: number; benchmark: number
}
export interface FeedItem { id: number; kind: string; text: string; at: string }

export interface GameState {
  server_now: string
  kicked?: boolean
  room: Room
  me: string
  players: Player[]
  companies: Company[]
  questions: Question[]
  offers: Offer[]
  results: Worth[]
  feed: FeedItem[]
}

export interface PublicRoom { code: string; name: string; max_players: number; players: number; leader: string; capital: number }
export interface Session { roomId: string; token: string; playerId: string; code: string; nickname?: string }
