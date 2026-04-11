import { ArenaForgeEvent, ArenaForgeOptions, GameMessage, PlatformMessage, SessionConfig } from './types';

export class ArenaForge {
  private session: SessionConfig | null = null;
  private debug: boolean;
  private handlers: Map<ArenaForgeEvent, Array<(data?: any) => void>> = new Map();
  private isInsideArenaForge: boolean;
  private destroyed = false;

  constructor(options: ArenaForgeOptions = {}) {
    this.debug = options.debug ?? false;
    this.isInsideArenaForge = window !== window.parent;

    if (this.isInsideArenaForge) {
      window.addEventListener('message', this.handleMessage);
      this.sendToParent({ type: 'AF_READY' });
      this.log('ArenaForge SDK initialized (iframe mode)');
    } else {
      this.log('ArenaForge SDK initialized (standalone mode)');
    }
  }

  on(event: 'sessionStart', handler: (session: SessionConfig) => void): void;
  on(event: 'sessionPause', handler: () => void): void;
  on(event: 'sessionResume', handler: () => void): void;
  on(event: 'sessionTerminate', handler: (reason: string) => void): void;
  on(event: ArenaForgeEvent, handler: (data?: any) => void): void {
    if (!this.handlers.has(event)) {
      this.handlers.set(event, []);
    }
    this.handlers.get(event)!.push(handler);
  }

  submitScore(score: number, metadata?: Record<string, number | string>): void {
    this.log(`Submitting score: ${score}`);
    this.sendToParent({
      type: 'AF_SCORE_SUBMIT',
      score,
      meta: metadata,
    });
  }

  updateScore(score: number, metadata?: Record<string, number | string>): void {
    this.log(`Updating score: ${score}`);
    this.sendToParent({
      type: 'AF_SCORE_UPDATE',
      score,
      meta: metadata,
    });
  }

  isArenaForge(): boolean {
    return this.isInsideArenaForge;
  }

  getSession(): SessionConfig | null {
    return this.session;
  }

  destroy(): void {
    if (this.destroyed) return;
    this.destroyed = true;
    window.removeEventListener('message', this.handleMessage);
    this.handlers.clear();
    this.session = null;
    this.log('ArenaForge SDK destroyed');
  }

  private handleMessage = (event: MessageEvent<PlatformMessage>): void => {
    const { data } = event;
    if (!data?.type?.startsWith('AF_')) return;

    this.log(`Received: ${data.type}`);

    switch (data.type) {
      case 'AF_SESSION_START':
        this.session = {
          id: data.sessionId!,
          tournamentId: '',
          matchId: '',
          playerId: '',
          config: data.config ?? {},
        };
        this.emit('sessionStart', this.session);
        break;
      case 'AF_SESSION_PAUSE':
        this.emit('sessionPause');
        break;
      case 'AF_SESSION_RESUME':
        this.emit('sessionResume');
        break;
      case 'AF_SESSION_TERMINATE':
        this.emit('sessionTerminate', data.reason ?? 'unknown');
        break;
    }
  };

  private emit(event: ArenaForgeEvent, data?: any): void {
    const handlers = this.handlers.get(event);
    if (handlers) {
      handlers.forEach(h => h(data));
    }
  }

  private sendToParent(msg: GameMessage): void {
    if (this.isInsideArenaForge && !this.destroyed) {
      window.parent.postMessage(msg, '*');
    }
  }

  private log(message: string): void {
    if (this.debug) {
      console.log(`[ArenaForge] ${message}`);
    }
  }
}
