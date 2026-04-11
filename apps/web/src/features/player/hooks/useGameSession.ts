import { useCallback, useEffect, useRef, useState } from 'react';
import { GameMessage, GameSession, PlatformMessage } from '../types/session';

interface UseGameSessionOptions {
  gameId: string;
  buildUrl: string;
  tournamentId?: string;
  matchId?: string;
  onScoreSubmit?: (score: number, meta?: Record<string, unknown>) => void;
  onScoreUpdate?: (score: number, meta?: Record<string, unknown>) => void;
  onSessionEnd?: (reason: string) => void;
  onError?: (message: string) => void;
}

export function useGameSession(options: UseGameSessionOptions) {
  const { gameId, buildUrl, tournamentId, matchId, onScoreSubmit, onScoreUpdate, onSessionEnd, onError } = options;
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [session, setSession] = useState<GameSession>({
    id: crypto.randomUUID(),
    gameId,
    buildUrl,
    tournamentId,
    matchId,
    status: 'loading',
  });

  const sendMessage = useCallback((msg: PlatformMessage) => {
    iframeRef.current?.contentWindow?.postMessage(msg, '*');
  }, []);

  useEffect(() => {
    const handleMessage = (event: MessageEvent<GameMessage>) => {
      const { data } = event;
      if (!data?.type?.startsWith('AF_')) return;

      switch (data.type) {
        case 'AF_READY':
          setSession(prev => ({ ...prev, status: 'ready' }));
          sendMessage({
            type: 'AF_SESSION_START',
            sessionId: session.id,
            config: {},
          });
          setSession(prev => ({ ...prev, status: 'playing', startedAt: new Date() }));
          break;
        case 'AF_SCORE_SUBMIT':
          setSession(prev => ({ ...prev, score: data.score, status: 'completed', endedAt: new Date() }));
          onScoreSubmit?.(data.score!, data.meta);
          break;
        case 'AF_SCORE_UPDATE':
          setSession(prev => ({ ...prev, score: data.score }));
          onScoreUpdate?.(data.score!, data.meta);
          break;
        case 'AF_SESSION_END':
          setSession(prev => ({ ...prev, status: 'completed', endedAt: new Date() }));
          onSessionEnd?.(data.reason || 'completed');
          break;
        case 'AF_ERROR':
          setSession(prev => ({ ...prev, status: 'error' }));
          onError?.(data.message || 'Unknown game error');
          break;
      }
    };

    window.addEventListener('message', handleMessage);
    return () => window.removeEventListener('message', handleMessage);
  }, [session.id, sendMessage, onScoreSubmit, onScoreUpdate, onSessionEnd, onError]);

  const pause = useCallback(() => sendMessage({ type: 'AF_SESSION_PAUSE' }), [sendMessage]);
  const resume = useCallback(() => sendMessage({ type: 'AF_SESSION_RESUME' }), [sendMessage]);
  const terminate = useCallback((reason: string) => {
    sendMessage({ type: 'AF_SESSION_TERMINATE', reason });
    setSession(prev => ({ ...prev, status: 'completed', endedAt: new Date() }));
  }, [sendMessage]);

  return { session, iframeRef, pause, resume, terminate };
}
