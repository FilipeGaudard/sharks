import { useCallback, useEffect, useRef, useState } from 'react'
import { action, connectRoom, getState, type Status } from './api'
import type { GameState, Session } from './types'

/**
 * Sincroniza o estado da sala com o servidor.
 * - O WebSocket entrega o estado a cada mudança.
 * - Enquanto ele estiver fora do ar, busca o estado a cada 3 segundos.
 * As fases avançam no servidor; o cliente só mostra a contagem regressiva.
 */
export function useRoom(session: Session) {
  const [state, setState] = useState<GameState | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [fatal, setFatal] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [status, setStatus] = useState<Status>('connecting')
  const offset = useRef(0) // servidor - cliente (ms)
  const newest = useRef(0) // server_now do estado mais recente já aplicado

  // O relógio do servidor nunca anda para trás dentro de uma sala,
  // então um estado mais antigo que o atual chegou fora de ordem e é descartado.
  const apply = useCallback((s: GameState) => {
    const at = s.server_now ? Date.parse(s.server_now) : 0
    if (at && at < newest.current) return
    if (at) { newest.current = at; offset.current = at - Date.now() }
    setState(s)
  }, [])

  const sync = useCallback(async () => {
    try {
      apply(await getState(session.roomId, session.token))
      setError(null)
    } catch (e) {
      const msg = (e as Error).message
      if (/Sessão inválida|Sala não encontrada|saiu desta sala/.test(msg)) setFatal(msg)
      else setError(msg)
    }
  }, [session.roomId, session.token, apply])

  const act = useCallback(async (fn: string, args: Record<string, unknown> = {}) => {
    setBusy(true)
    try {
      const s = await action(session.roomId, session.token, fn, args)
      if (s && s.room) apply(s)
      setError(null)
      return true
    } catch (e) {
      setError((e as Error).message)
      void sync()
      return false
    } finally {
      setBusy(false)
    }
  }, [session.roomId, session.token, apply, sync])

  useEffect(() => {
    void sync()
    return connectRoom(session.roomId, session.token, apply, setStatus)
  }, [session.roomId, session.token, apply, sync])

  // reserva: sem WebSocket, busca o estado de tempos em tempos
  const live = status === 'online'
  useEffect(() => {
    if (live) return
    const t = setInterval(() => void sync(), 3000)
    return () => clearInterval(t)
  }, [live, sync])

  const now = useCallback(() => Date.now() + offset.current, [])
  return { state, error, setError, fatal, busy, act, sync, now, live, status }
}

export function useCountdown(deadline: string | null | undefined, now: () => number) {
  const [left, setLeft] = useState(0)
  useEffect(() => {
    if (!deadline) { setLeft(0); return }
    const tick = () => setLeft(Math.max(0, Math.ceil((Date.parse(deadline) - now()) / 1000)))
    tick()
    const t = setInterval(tick, 250)
    return () => clearInterval(t)
  }, [deadline, now])
  return left
}
