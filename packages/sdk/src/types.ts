export interface SessionConfig {
  id: string;
  tournamentId: string;
  matchId: string;
  playerId: string;
  config: Record<string, unknown>;
}

export interface ScorePayload {
  score: number;
  metadata?: Record<string, number | string>;
}

export type GameMessageType = 'AF_READY' | 'AF_SCORE_SUBMIT' | 'AF_SCORE_UPDATE' | 'AF_SESSION_END' | 'AF_ERROR';

export interface GameMessage {
  type: GameMessageType;
  score?: number;
  meta?: Record<string, number | string>;
  reason?: 'completed' | 'quit';
  message?: string;
}

export type PlatformMessageType = 'AF_SESSION_START' | 'AF_SESSION_PAUSE' | 'AF_SESSION_RESUME' | 'AF_SESSION_TERMINATE';

export interface PlatformMessage {
  type: PlatformMessageType;
  sessionId?: string;
  config?: Record<string, unknown>;
  reason?: string;
}

export type ArenaForgeEvent = 'sessionStart' | 'sessionPause' | 'sessionResume' | 'sessionTerminate';

export interface ArenaForgeOptions {
  debug?: boolean;
}
