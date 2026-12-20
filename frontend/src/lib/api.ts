// Fala com o servidor Go: REST para as ações e WebSocket para receber o estado.
import type { GameState, PublicRoom } from './types'

export class GameError extends Error {
  code: string
  constructor(message: string, code = 'error') { super(message); this.code = code }
}

export type Status = 'connecting' | 'online' | 'lost'

/** Em produção, VITE_API_URL aponta para o servidor. Em desenvolvimento fica vazio e o Vite faz proxy de /api. */
export const API_URL = ((import.meta.env.VITE_API_URL as string | undefined) || '').replace(/\/$/, '')

async function http<T>(method: string, path: string, token?: string | null, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`${API_URL}/api${path}`, {
      method,
      headers: {
        ...(body !== undefined ? { 'content-type': 'application/json' } : {}),
        ...(token ? { authorization: `Bearer ${token}` } : {}),
      },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch {
    throw new GameError('Sem conexão com o servidor. Tentando de novo...', 'offline')
  }
  const text = await res.text()
  let data: unknown = null
  try { data = text ? JSON.parse(text) : null } catch { /* resposta que não é JSON */ }
  if (!res.ok) {
    const err = (data as { error?: { code?: string; message?: string } } | null)?.error
    throw new GameError(err?.message || `Erro ${res.status}`, err?.code || 'error')
  }
  return data as T
}

export interface JoinResult { room_id: string; code: string; token: string; player_id: string; reconnected?: boolean }

export function createRoom(body: {
  nickname: string; avatar: number; name: string; is_public: boolean; max_players: number; settings: unknown
}) {
  return http<JoinResult>('POST', '/rooms', null, body)
}

export function joinRoom(body: { code: string; nickname: string; avatar: number; token?: string | null }) {
  return http<JoinResult>('POST', '/rooms/join', null, body)
}

export function getState(roomId: string, token: string) {
  return http<GameState>('GET', `/rooms/${roomId}/state`, token)
}

// Cada ação do jogo vira uma rota. Os nomes das ações são os mesmos que as telas já usavam.
type Route = [method: string, path: (a: Record<string, unknown>) => string, body?: (a: Record<string, unknown>) => unknown]
const ROUTES: Record<string, Route> = {
  set_ready:        ['POST', () => 'ready', (a) => ({ ready: a.p_ready })],
  update_room:      ['PATCH', () => '', (a) => ({ name: a.p_name, is_public: a.p_is_public, max_players: a.p_max_players, settings: a.p_settings })],
  kick_player:      ['POST', () => 'kick', (a) => ({ player_id: a.p_target })],
  add_bot:          ['POST', () => 'bots', (a) => ({ level: a.p_level })],
  remove_bot:       ['DELETE', (a) => `bots/${a.p_target}`],
  start_game:       ['POST', () => 'start'],
  choose_specialty: ['POST', () => 'specialty', (a) => ({ specialty: a.p_specialty, style: a.p_style })],
  ack_phase:        ['POST', () => 'ack', (a) => ({ seq: a.p_seq })],
  ask_question:     ['POST', () => 'question', (a) => ({ theme: a.p_theme, tone: a.p_tone })],
  pass_questions:   ['POST', () => 'questions/done'],
  place_offer:      ['POST', () => 'offer', (a) => ({ action: a.p_action, amount: a.p_amount, percent: a.p_percent })],
  respond_counter:  ['POST', () => 'counter', (a) => ({ accept: a.p_accept })],
  play_again:       ['POST', () => 'play-again'],
  leave_room:       ['POST', () => 'leave'],
  close_room:       ['POST', () => 'close'],
}

/** Executa uma ação de jogo e devolve o novo estado. */
export function action(roomId: string, token: string, fn: string, args: Record<string, unknown> = {}) {
  const route = ROUTES[fn]
  if (!route) return Promise.reject(new GameError(`Ação desconhecida: ${fn}`))
  const [method, path, body] = route
  const p = path(args)
  return http<GameState>(method, `/rooms/${roomId}${p ? `/${p}` : ''}`, token, body ? body(args) : undefined)
}

/** Lista de salas públicas, atualizada a cada 5 segundos. */
export function watchPublicRooms(cb: (rooms: PublicRoom[]) => void): () => void {
  let alive = true
  const load = () => http<PublicRoom[]>('GET', '/rooms/public').then((r) => alive && cb(r)).catch(() => alive && cb([]))
  void load()
  const t = setInterval(load, 5000)
  return () => { alive = false; clearInterval(t) }
}

/**
 * Abre o WebSocket da sala. O servidor envia o estado inteiro a cada mudança.
 * Reconecta sozinho, com espera crescente (1 s, 2 s, 4 s... até 15 s).
 */
export function connectRoom(roomId: string, token: string, onState: (s: GameState) => void, onStatus: (s: Status) => void): () => void {
  let ws: WebSocket | null = null
  let closed = false
  let retry = 0
  let timer: ReturnType<typeof setTimeout> | undefined

  const base = API_URL || location.origin
  const url = `${base.replace(/^http/, 'ws')}/api/rooms/${roomId}/ws`

  const open = () => {
    if (closed) return
    onStatus(retry === 0 ? 'connecting' : 'lost')
    ws = new WebSocket(url)
    // o token vai na primeira mensagem, não na URL, para não aparecer em logs
    ws.onopen = () => ws?.send(JSON.stringify({ type: 'auth', token }))
    ws.onmessage = (ev) => {
      try {
        const m = JSON.parse(ev.data as string) as { type: string; state?: GameState }
        if (m.type === 'state' && m.state) { retry = 0; onStatus('online'); onState(m.state) }
      } catch { /* mensagem inválida */ }
    }
    ws.onclose = () => {
      if (closed) return
      onStatus('lost')
      timer = setTimeout(open, Math.min(15000, 1000 * 2 ** retry++))
    }
    ws.onerror = () => ws?.close()
  }
  open()

  return () => {
    closed = true
    clearTimeout(timer)
    ws?.close()
  }
}
