# ArenaForge — Product Requirements Document (PRD)

> **"The competitive layer for browser games."**
> If your game runs in a browser, we make it tournament-ready with 10 lines of code.

**Version:** 1.0 (MVP)
**Last Updated:** March 2026
**Status:** Development-Ready

---

## Table of Contents

- [1. Product Overview](#1-product-overview)
- [2. User Personas](#2-user-personas)
- [3. Functional Requirements — MVP](#3-functional-requirements--mvp)
  - [FR-01: Authentication & Authorization](#fr-01-authentication--authorization)
  - [FR-02: Tenant Management](#fr-02-tenant-management)
  - [FR-03: Game Registration & Build Management](#fr-03-game-registration--build-management)
  - [FR-04: In-Browser Game Player](#fr-04-in-browser-game-player)
  - [FR-05: Score Reporting SDK](#fr-05-score-reporting-sdk)
  - [FR-06: Tournament Engine](#fr-06-tournament-engine)
  - [FR-07: Player & Team Management](#fr-07-player--team-management)
  - [FR-08: Leaderboard System](#fr-08-leaderboard-system)
  - [FR-09: Game Jam Engine](#fr-09-game-jam-engine)
  - [FR-10: Jam-to-Tournament Conversion](#fr-10-jam-to-tournament-conversion)
  - [FR-11: Payment Integration](#fr-11-payment-integration)
  - [FR-12: Admin Dashboard](#fr-12-admin-dashboard)
  - [FR-13: ArenaForge CLI](#fr-13-arenaforge-cli)
- [4. Non-Functional Requirements](#4-non-functional-requirements)
- [5. Data Model](#5-data-model)
- [6. API Contract Summary](#6-api-contract-summary)
- [7. WebSocket Events](#7-websocket-events)
- [8. Release Roadmap](#8-release-roadmap)
- [9. Out of Scope (Explicit)](#9-out-of-scope-explicit)
- [10. Acceptance Criteria Template](#10-acceptance-criteria-template)

---

## 1. Product Overview

ArenaForge is a **WebXR-native competitive gaming platform** that enables browser-game developers to run tournaments, game jams, and leaderboards — where the game plays, scores, and brackets all happen inside the browser.

**Three Differentiators:**

| # | Differentiator | One-Liner |
|---|---------------|-----------|
| 1 | Play-in-Browser Tournaments | Players click a link, the game loads, score auto-submits, bracket updates live. Zero downloads. |
| 2 | Game Jam → Tournament Pipeline | Jam submissions become instant tournaments. One platform from creation to competition. |
| 3 | Developer-First SDK | `npm install @arenaforge/sdk` — 10 lines of code to make any browser game tournament-ready. |

**Target Users:** Indie game developers building browser games (Three.js, Unity WebGL, Babylon.js, Godot Web, PlayCanvas, A-Frame).

**NOT for:** AAA publishers, native PC/console tournaments, game distribution/publishing.

---

## 2. User Personas

### P1: Game Developer (Primary)

| Attribute | Detail |
|-----------|--------|
| **Who** | Indie dev or small studio building browser/WebGL/WebXR games |
| **Goal** | Turn their game into a competitive experience with minimal effort |
| **Pain** | itch.io has no tournaments; Battlefy does not host games; no one does both |
| **Key Actions** | Register game, upload WebGL build, integrate SDK, create tournament, run jams |
| **Success Metric** | Time from "game built" to "live tournament with players" < 30 minutes |

### P2: Tournament Organizer

| Attribute | Detail |
|-----------|--------|
| **Who** | Community manager, esports enthusiast, VR arcade operator |
| **Goal** | Run competitive events for browser games |
| **Pain** | Existing platforms (Battlefy, start.gg) cannot host browser games or auto-score |
| **Key Actions** | Create tournaments, manage brackets, approve scores, distribute prizes |
| **Success Metric** | Tournament setup < 10 minutes, zero manual score entry for SDK-integrated games |

### P3: Player / Competitor

| Attribute | Detail |
|-----------|--------|
| **Who** | Gamer who wants competitive browser gaming |
| **Goal** | Find, join, and compete in tournaments |
| **Pain** | No single platform to discover and play competitive browser games |
| **Key Actions** | Browse tournaments, register, play in-browser, view brackets and leaderboards |
| **Success Metric** | Click-to-play < 5 seconds, live bracket updates during play |

### P4: Platform Admin (Tenant Admin)

| Attribute | Detail |
|-----------|--------|
| **Who** | Studio owner or organizer managing their tenant space |
| **Goal** | Customize branding, manage games, oversee tournaments, view analytics |
| **Key Actions** | Configure tenant branding, manage team roles, view revenue dashboard |
| **Success Metric** | Full tenant setup (branding + first game + first tournament) < 1 hour |

---

## 3. Functional Requirements — MVP

Each requirement includes: description, user stories, acceptance criteria, and API surface.

---

### FR-01: Authentication & Authorization

**Priority:** P0 (Blocker)

**Description:** Secure user registration, login, and role-based access. JWT-based auth with refresh tokens. Support for future OAuth/OIDC integration (Keycloak, Auth0).

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-01.1 | As a player, I can register with email + password so I can participate in tournaments | P0 |
| US-01.2 | As a player, I can log in and receive a JWT token so I can access protected endpoints | P0 |
| US-01.3 | As a player, I can refresh my token without re-entering credentials | P0 |
| US-01.4 | As an admin, I can assign roles (admin, organizer, player) to users within my tenant | P0 |
| US-01.5 | As the system, I enforce role-based access on all protected endpoints | P0 |
| US-01.6 | As a player, I can reset my password via email | P1 |

**Acceptance Criteria (US-01.1):**
- `POST /api/v1/auth/register` accepts `{email, password, displayName}`
- Password is hashed with bcrypt (cost factor >= 12)
- Duplicate email returns 409 Conflict
- Successful registration returns 201 with JWT + refresh token
- JWT payload contains: `userId`, `tenantId`, `roles[]`, `exp`

**Acceptance Criteria (US-01.4):**
- Roles: `super_admin`, `tenant_admin`, `organizer`, `player`
- `super_admin` can manage all tenants (platform-level)
- `tenant_admin` can manage users, games, tournaments within their tenant only
- `organizer` can create/manage tournaments and jams within their tenant
- `player` can register, join, compete, and view content

**API Surface:**
```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
POST   /api/v1/auth/forgot-password          (P1)
POST   /api/v1/auth/reset-password            (P1)
GET    /api/v1/auth/me
```

---

### FR-02: Tenant Management

**Priority:** P0 (Blocker)

**Description:** Multi-tenant isolation where each game studio or organizer operates in their own branded space. Supports shared database (row-level isolation) and dedicated database modes.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-02.1 | As a super admin, I can create a new tenant with name, slug, and plan tier | P0 |
| US-02.2 | As a tenant admin, I can update my tenant's branding (logo, colors, domain) | P0 |
| US-02.3 | As the system, I resolve the current tenant from X-Tenant-ID header or subdomain | P0 |
| US-02.4 | As the system, every database query is scoped to the current tenant | P0 |
| US-02.5 | As a tenant admin, I can view usage metrics (games, tournaments, players, storage) | P1 |
| US-02.6 | As a tenant admin, I can generate/revoke API keys for SDK integration | P0 |

**Acceptance Criteria (US-02.3):**
- Tenant resolved in order: `X-Tenant-ID` header → subdomain → default tenant
- Invalid/missing tenant returns 400
- Tenant ID injected into request context and available to all downstream layers
- No query in the system executes without tenant_id in the WHERE clause (shared mode)

**Acceptance Criteria (US-02.2):**
- Branding config stored as JSONB: `{logo_url, primary_color, secondary_color, font_family, custom_css}`
- Frontend reads branding from `/api/v1/tenants/me/branding` and applies to MUI theme
- Custom domain mapping: tenant admin submits domain, system validates DNS CNAME

**Data Model — Tenants:**
```
tenants
  id              UUID PRIMARY KEY
  name            VARCHAR(255) NOT NULL
  slug            VARCHAR(100) UNIQUE NOT NULL
  domain          VARCHAR(255) UNIQUE             -- custom domain (nullable)
  plan_tier       ENUM('free','pro','business','enterprise') DEFAULT 'free'
  branding        JSONB DEFAULT '{}'
  settings        JSONB DEFAULT '{}'
  api_key_hash    VARCHAR(255)                    -- hashed API key for SDK auth
  is_active       BOOLEAN DEFAULT true
  created_at      TIMESTAMPTZ NOT NULL
  updated_at      TIMESTAMPTZ NOT NULL
```

**API Surface:**
```
POST   /api/v1/tenants                         (super_admin only)
GET    /api/v1/tenants/me
PUT    /api/v1/tenants/me
PUT    /api/v1/tenants/me/branding
POST   /api/v1/tenants/me/api-keys
DELETE /api/v1/tenants/me/api-keys/:keyId
GET    /api/v1/tenants/me/usage                 (P1)
```

---

### FR-03: Game Registration & Build Management

**Priority:** P0 (Blocker)

**Description:** Developers register games, upload WebGL builds, and manage versions. Builds are stored in object storage (S3/MinIO) and served via CDN for the in-browser player.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-03.1 | As a developer, I can register a new game with title, genre, description, and platform tags | P0 |
| US-03.2 | As a developer, I can upload a WebGL build (zip) for my game | P0 |
| US-03.3 | As a developer, I can upload a thumbnail and screenshots for my game | P0 |
| US-03.4 | As a developer, I can manage multiple build versions (upload new, set active, rollback) | P1 |
| US-03.5 | As a developer, I can set my game's status (draft, published, archived) | P0 |
| US-03.6 | As a developer, I can view analytics per game (plays, avg session, completion rate) | P2 |

**Acceptance Criteria (US-03.2):**
- Accepts .zip upload up to 100MB (configurable per plan tier)
- Validates zip structure: must contain `index.html` at root or first directory level
- Extracts and stores in object storage: `/{tenant_id}/{game_id}/{version}/`
- Returns the build URL that the in-browser player will use
- Runs basic security scan: no external script references outside the build (CSP compliance check)
- Virus scan on upload (ClamAV or similar — P1)

**Acceptance Criteria (US-03.1):**
- Platform tags: multi-select from `[threejs, unity_webgl, babylon, godot, playcanvas, aframe, webxr, html5_2d]`
- Genre tags: multi-select from `[action, puzzle, strategy, racing, shooter, sports, rhythm, casual, arcade, vr]`
- Slug auto-generated from title, unique within tenant

**Data Model — Games:**
```
games
  id              UUID PRIMARY KEY
  tenant_id       UUID NOT NULL REFERENCES tenants(id)
  title           VARCHAR(255) NOT NULL
  slug            VARCHAR(255) NOT NULL
  description     TEXT
  genre           VARCHAR(50)[]                    -- array of genre tags
  platform_tags   VARCHAR(50)[]                    -- array of platform tags
  status          ENUM('draft','published','archived') DEFAULT 'draft'
  thumbnail_url   VARCHAR(512)
  screenshots     JSONB DEFAULT '[]'               -- array of image URLs
  active_build_id UUID                             -- FK to game_builds
  settings        JSONB DEFAULT '{}'               -- game-specific config
  created_by      UUID NOT NULL REFERENCES players(id)
  created_at      TIMESTAMPTZ NOT NULL
  updated_at      TIMESTAMPTZ NOT NULL
  UNIQUE(tenant_id, slug)

game_builds
  id              UUID PRIMARY KEY
  game_id         UUID NOT NULL REFERENCES games(id)
  version         VARCHAR(50) NOT NULL             -- semver or sequential
  build_url       VARCHAR(512) NOT NULL            -- object storage URL
  size_bytes      BIGINT
  checksum        VARCHAR(64)                      -- SHA-256
  entry_point     VARCHAR(255) DEFAULT 'index.html'
  status          ENUM('uploading','processing','ready','failed') DEFAULT 'uploading'
  uploaded_at     TIMESTAMPTZ NOT NULL
```

**API Surface:**
```
POST   /api/v1/games
GET    /api/v1/games
GET    /api/v1/games/:id
PUT    /api/v1/games/:id
DELETE /api/v1/games/:id
POST   /api/v1/games/:id/builds              (multipart/form-data, .zip)
GET    /api/v1/games/:id/builds
PUT    /api/v1/games/:id/builds/:buildId/activate
GET    /api/v1/games/:id/builds/:buildId/url  (signed URL for player)
```

---

### FR-04: In-Browser Game Player

**Priority:** P0 (Blocker — Core Differentiator #1)

**Description:** Sandboxed iframe-based player that loads WebGL builds directly in the browser. Communicates with the platform via postMessage API for score reporting, session lifecycle, and UI overlay.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-04.1 | As a player, I can play a game directly in the browser without any download | P0 |
| US-04.2 | As a player, when I play in a tournament, my score auto-submits when the session ends | P0 |
| US-04.3 | As the system, game builds execute in a sandboxed iframe with strict CSP | P0 |
| US-04.4 | As a player, I see a loading indicator while the game build downloads | P0 |
| US-04.5 | As the system, I record session start/end timestamps for dispute resolution | P0 |
| US-04.6 | As a player on mobile, the game player adapts to my screen size (responsive) | P1 |

**Acceptance Criteria (US-04.3):**
- iframe attributes: `sandbox="allow-scripts allow-same-origin" allow="gamepad; xr-spatial-tracking"`
- Content Security Policy headers on the iframe source prevent external network calls except to ArenaForge API
- Game build served from a separate subdomain or CDN origin (origin isolation)
- postMessage communication uses a structured message protocol with origin validation

**Acceptance Criteria (US-04.2):**
- SDK inside the game calls `arenaforge.reportScore(score, metadata)` via postMessage
- Platform parent frame receives the score, validates session token, and submits to tournament engine
- Score submission closes the game session — no further score updates accepted
- If network fails during submission, score queued locally and retried (SDK responsibility)

**Message Protocol (postMessage):**
```typescript
// Game → Platform (inbound messages)
type GameMessage =
  | { type: 'AF_READY' }                                    // Game loaded, ready to play
  | { type: 'AF_SCORE_SUBMIT'; score: number; meta?: object }  // Final score
  | { type: 'AF_SCORE_UPDATE'; score: number; meta?: object }  // Live score update
  | { type: 'AF_SESSION_END'; reason: 'completed' | 'quit' }  // Session ended
  | { type: 'AF_ERROR'; message: string }                    // Game error

// Platform → Game (outbound messages)
type PlatformMessage =
  | { type: 'AF_SESSION_START'; sessionId: string; config: object }  // Start playing
  | { type: 'AF_SESSION_PAUSE' }                                     // Pause (e.g., tab switch)
  | { type: 'AF_SESSION_RESUME' }                                    // Resume
  | { type: 'AF_SESSION_TERMINATE'; reason: string }                 // Force end
```

**Component Structure (React):**
```
features/player/
  components/
    GamePlayer.tsx           -- iframe container with sandbox attrs
    GamePlayerOverlay.tsx    -- Score HUD, timer, session status
    GamePlayerLoading.tsx    -- Loading/progress indicator
  hooks/
    useGameSession.ts        -- postMessage listener, session lifecycle
    useScoreSubmission.ts    -- Score capture and API submission
  services/
    sessionApi.ts            -- Create/close session, submit score
  types/
    session.ts               -- Session, GameMessage, PlatformMessage types
```

---

### FR-05: Score Reporting SDK

**Priority:** P0 (Blocker — Core Differentiator #3)

**Description:** Lightweight JavaScript SDK (<5KB gzipped) that game developers embed in their games to report scores, manage sessions, and connect to ArenaForge infrastructure.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-05.1 | As a developer, I can install the SDK via `npm install @arenaforge/sdk` | P0 |
| US-05.2 | As a developer, I can make my game tournament-ready in under 10 lines of code | P0 |
| US-05.3 | As a developer, the SDK auto-detects if it is running inside ArenaForge or standalone | P0 |
| US-05.4 | As a developer, the SDK provides TypeScript types for all messages and configs | P0 |
| US-05.5 | As a developer, I can send live score updates during gameplay | P1 |

**Acceptance Criteria (US-05.2):**
```typescript
// This is the ENTIRE integration a developer needs:
import { ArenaForge } from '@arenaforge/sdk';

const af = new ArenaForge();

af.on('sessionStart', (session) => {
  console.log('Tournament match started:', session.id);
  startGame();
});

// When game ends:
function onGameOver(finalScore: number) {
  af.submitScore(finalScore, {
    kills: 12,
    time: 94.5,
    accuracy: 0.87,
  });
}
```

**SDK Public API:**
```typescript
class ArenaForge {
  constructor(options?: { debug?: boolean });

  // Lifecycle
  on(event: 'sessionStart', handler: (session: SessionConfig) => void): void;
  on(event: 'sessionPause', handler: () => void): void;
  on(event: 'sessionResume', handler: () => void): void;
  on(event: 'sessionTerminate', handler: (reason: string) => void): void;

  // Score reporting
  submitScore(score: number, metadata?: Record<string, number | string>): void;
  updateScore(score: number, metadata?: Record<string, number | string>): void;

  // Environment detection
  isArenaForge(): boolean;         // true if running inside ArenaForge iframe
  getSession(): SessionConfig | null;

  // Cleanup
  destroy(): void;
}

interface SessionConfig {
  id: string;
  tournamentId: string;
  matchId: string;
  playerId: string;
  config: Record<string, unknown>;  // Game-specific settings from tournament
}
```

**Package Structure:**
```
packages/sdk/
  src/
    index.ts              -- Main export
    arenaforge.ts         -- ArenaForge class implementation
    transport.ts          -- postMessage abstraction (iframe vs standalone)
    types.ts              -- All TypeScript interfaces
    utils.ts              -- Helpers (origin validation, debounce)
  package.json            -- name: @arenaforge/sdk, <5KB gzipped target
  tsconfig.json
  rollup.config.js        -- Bundle as ESM + CJS + UMD
  README.md               -- Developer quickstart guide
```

---

### FR-06: Tournament Engine

**Priority:** P0 (Blocker)

**Description:** Core tournament management supporting multiple bracket formats, automated progression, and real-time updates via WebSocket.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-06.1 | As an organizer, I can create a tournament linked to a game with configurable format | P0 |
| US-06.2 | As a player, I can register for an open tournament (free or paid entry) | P0 |
| US-06.3 | As the system, I auto-generate brackets based on registered participants and seeding | P0 |
| US-06.4 | As the system, I advance brackets automatically when match scores are submitted | P0 |
| US-06.5 | As a player, I receive real-time bracket updates via WebSocket | P0 |
| US-06.6 | As an organizer, I can manually override match results and resolve disputes | P0 |
| US-06.7 | As an organizer, I can set tournament schedule (start time, check-in window) | P1 |
| US-06.8 | As a player, I can check in before a tournament starts | P1 |

**Supported Bracket Formats (MVP):**

| Format | Description | When to Use |
|--------|-------------|-------------|
| Single Elimination | Lose once, you are out. Log2(N) rounds. | Quick tournaments, small player counts |
| Double Elimination | Two losses to eliminate. Winners + Losers brackets. | Fair tournaments, medium player counts |
| Round Robin | Everyone plays everyone. Points-based ranking. | Leagues, skill-based ranking |

**Acceptance Criteria (US-06.3):**
- Single Elimination: generates N-1 matches arranged in a binary tree
- Double Elimination: generates winners bracket + losers bracket + grand final
- Round Robin: generates N*(N-1)/2 matches for N participants
- Seeding options: random, ELO-based (if player has history), manual
- Bye handling: if participants are not a power of 2 (single/double elim), top seeds get byes

**Acceptance Criteria (US-06.4):**
- When both scores for a match are submitted (or organizer overrides), the winner advances
- Next match in bracket is auto-populated with the winner
- WebSocket event `bracket.update` pushed to all connected clients viewing this tournament
- Final match completion triggers tournament status change to `completed`
- Leaderboard auto-updated with final standings

**Tournament State Machine:**
```
draft → open → in_progress → completed
  │       │         │
  └───────┴─────────┴──→ cancelled
```

**Transition Rules:**
- `draft → open`: organizer publishes (requires game_id, bracket_type, max_players set)
- `open → in_progress`: organizer starts OR auto-start at scheduled time (if check-in complete)
- `in_progress → completed`: all matches resolved
- `any → cancelled`: organizer cancels (triggers refund if paid)

**Data Model — Tournaments & Matches:**
```
tournaments
  id              UUID PRIMARY KEY
  tenant_id       UUID NOT NULL REFERENCES tenants(id)
  game_id         UUID NOT NULL REFERENCES games(id)
  name            VARCHAR(255) NOT NULL
  slug            VARCHAR(255) NOT NULL
  description     TEXT
  status          ENUM('draft','open','in_progress','completed','cancelled')
  bracket_type    ENUM('single_elimination','double_elimination','round_robin','swiss')
  max_players     INT NOT NULL
  entry_fee       BIGINT DEFAULT 0                 -- in paise (smallest currency unit)
  prize_pool      BIGINT DEFAULT 0
  prize_config    JSONB DEFAULT '{}'               -- distribution: {1st: 60%, 2nd: 30%, 3rd: 10%}
  scoring_config  JSONB DEFAULT '{}'               -- what constitutes a "score"
  seeding         ENUM('random','elo','manual') DEFAULT 'random'
  rules           TEXT                             -- markdown rules text
  start_at        TIMESTAMPTZ
  end_at          TIMESTAMPTZ
  checkin_start   TIMESTAMPTZ                      -- P1
  checkin_end     TIMESTAMPTZ                      -- P1
  created_by      UUID NOT NULL
  created_at      TIMESTAMPTZ NOT NULL
  updated_at      TIMESTAMPTZ NOT NULL
  UNIQUE(tenant_id, slug)

tournament_registrations
  id              UUID PRIMARY KEY
  tournament_id   UUID NOT NULL REFERENCES tournaments(id)
  participant_id  UUID NOT NULL                    -- player_id or team_id
  participant_type ENUM('player','team')
  status          ENUM('registered','checked_in','withdrawn','disqualified')
  seed            INT                              -- assigned during bracket generation
  registered_at   TIMESTAMPTZ NOT NULL
  UNIQUE(tournament_id, participant_id)

matches
  id              UUID PRIMARY KEY
  tournament_id   UUID NOT NULL REFERENCES tournaments(id)
  round           INT NOT NULL                     -- 1, 2, 3...
  position        INT NOT NULL                     -- position within round
  bracket_side    ENUM('winners','losers','final') DEFAULT 'winners'
  participant_1   UUID                             -- nullable until bracket populated
  participant_2   UUID
  score_1         JSONB                            -- flexible: {points: 150, time: 94.5}
  score_2         JSONB
  winner_id       UUID
  status          ENUM('pending','in_progress','completed','disputed','bye')
  scheduled_at    TIMESTAMPTZ
  started_at      TIMESTAMPTZ
  completed_at    TIMESTAMPTZ
  next_match_id   UUID REFERENCES matches(id)      -- winner advances to this match
  metadata        JSONB DEFAULT '{}'               -- session recordings, dispute notes

  INDEX(tournament_id, round, position)
```

**API Surface:**
```
POST   /api/v1/tournaments
GET    /api/v1/tournaments
GET    /api/v1/tournaments/:id
PUT    /api/v1/tournaments/:id
DELETE /api/v1/tournaments/:id
POST   /api/v1/tournaments/:id/publish           -- draft → open
POST   /api/v1/tournaments/:id/start             -- open → in_progress
POST   /api/v1/tournaments/:id/cancel            -- any → cancelled
POST   /api/v1/tournaments/:id/register           -- player/team joins
DELETE /api/v1/tournaments/:id/register           -- player/team withdraws
GET    /api/v1/tournaments/:id/bracket            -- full bracket tree
GET    /api/v1/tournaments/:id/matches
GET    /api/v1/tournaments/:id/matches/:matchId
POST   /api/v1/tournaments/:id/matches/:matchId/score   -- submit score
PUT    /api/v1/tournaments/:id/matches/:matchId/override -- organizer override
GET    /api/v1/tournaments/:id/standings           -- current standings/leaderboard
```

---

### FR-07: Player & Team Management

**Priority:** P0

**Description:** Player profiles with cross-game identity, team creation and roster management.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-07.1 | As a player, I have a profile with display name, avatar, and bio | P0 |
| US-07.2 | As a player, I can create a team and invite other players | P0 |
| US-07.3 | As a team captain, I can manage roster (add, remove, set roles) | P0 |
| US-07.4 | As a player, I can view my tournament history and win/loss record | P1 |
| US-07.5 | As a player, I have per-game ELO/MMR ratings | P2 |

**Data Model — Players & Teams:**
```
players
  id              UUID PRIMARY KEY
  tenant_id       UUID NOT NULL REFERENCES tenants(id)
  user_id         UUID NOT NULL                    -- global auth user reference
  display_name    VARCHAR(100) NOT NULL
  avatar_url      VARCHAR(512)
  bio             TEXT
  stats           JSONB DEFAULT '{}'               -- {games_played, wins, losses}
  elo_ratings     JSONB DEFAULT '{}'               -- {game_id: rating}
  created_at      TIMESTAMPTZ NOT NULL
  updated_at      TIMESTAMPTZ NOT NULL
  UNIQUE(tenant_id, user_id)

teams
  id              UUID PRIMARY KEY
  tenant_id       UUID NOT NULL REFERENCES tenants(id)
  name            VARCHAR(100) NOT NULL
  slug            VARCHAR(100) NOT NULL
  logo_url        VARCHAR(512)
  captain_id      UUID NOT NULL REFERENCES players(id)
  game_id         UUID REFERENCES games(id)        -- team can be game-specific
  max_members     INT DEFAULT 5
  created_at      TIMESTAMPTZ NOT NULL
  UNIQUE(tenant_id, slug)

team_members
  team_id         UUID NOT NULL REFERENCES teams(id)
  player_id       UUID NOT NULL REFERENCES players(id)
  role            ENUM('captain','player','substitute','manager')
  joined_at       TIMESTAMPTZ NOT NULL
  PRIMARY KEY(team_id, player_id)
```

**API Surface:**
```
GET    /api/v1/players/me
PUT    /api/v1/players/me
GET    /api/v1/players/:id
GET    /api/v1/players/me/tournaments              -- tournament history
POST   /api/v1/teams
GET    /api/v1/teams
GET    /api/v1/teams/:id
PUT    /api/v1/teams/:id
POST   /api/v1/teams/:id/members                  -- invite/add member
DELETE /api/v1/teams/:id/members/:playerId         -- remove member
```

---

### FR-08: Leaderboard System

**Priority:** P0

**Description:** Real-time leaderboards per game and per tournament, backed by Redis sorted sets for O(log N) ranking operations.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-08.1 | As a player, I can view the leaderboard for any game or tournament | P0 |
| US-08.2 | As a player, I see my rank and score on the leaderboard in real-time | P0 |
| US-08.3 | As the system, leaderboard updates propagate via WebSocket within 1 second | P0 |
| US-08.4 | As an organizer, I can configure leaderboard scoring (highest, lowest, cumulative) | P0 |

**Leaderboard Types:**
- **Tournament Leaderboard:** Rankings within a specific tournament (auto-populated from match results)
- **Game Leaderboard:** All-time high scores for a game across all tournaments (global within tenant)

**Scoring Modes:**
- `highest` — highest single score wins (e.g., arcade games)
- `lowest` — lowest score wins (e.g., speedruns)
- `cumulative` — sum of all scores (e.g., season points)

**Implementation:**
- Redis sorted sets: `leaderboard:{tenant_id}:{scope}:{id}` → ZADD/ZRANK/ZRANGE
- Persistent copy in PostgreSQL for durability (async sync)
- WebSocket event `leaderboard.update` on every score change

**API Surface:**
```
GET    /api/v1/leaderboards/game/:gameId           -- game all-time leaderboard
GET    /api/v1/leaderboards/tournament/:tournamentId -- tournament leaderboard
GET    /api/v1/leaderboards/game/:gameId/me        -- my rank in game leaderboard
GET    /api/v1/leaderboards/tournament/:tournamentId/me
```

---

### FR-09: Game Jam Engine

**Priority:** P0 (Core Differentiator #2)

**Description:** Host game jams where developers submit browser games around a theme. Community votes determine winners. Winners can convert their games to tournaments.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-09.1 | As an organizer, I can create a game jam with theme, deadline, and rules | P0 |
| US-09.2 | As a developer, I can submit a game to an open jam (upload build + details) | P0 |
| US-09.3 | As a player, I can play jam submissions in-browser and vote/rate them | P0 |
| US-09.4 | As the system, I calculate fair rankings using Bayesian average scoring | P0 |
| US-09.5 | As an organizer, I can end the jam and publish final results | P0 |

**Scoring System — Bayesian Average:**
```
bayesian_score = (C * m + sum(votes)) / (C + vote_count)

Where:
  C = confidence threshold (e.g., 10 — minimum votes before score stabilizes)
  m = global mean score across all jam submissions
  sum(votes) = total of all individual votes for this submission
  vote_count = number of votes received

This prevents: a game with 1 vote of 5.0 ranking above a game with 50 votes averaging 4.8
```

**Rating Categories (per vote):**
- Overall (1-5 stars) — required
- Fun Factor (1-5) — optional
- Creativity (1-5) — optional
- Technical (1-5) — optional
- Theme Fit (1-5) — optional

**Jam State Machine:**
```
draft → submissions_open → voting_open → completed
  │          │                  │
  └──────────┴──────────────────┴──→ cancelled
```

**Data Model — Jams:**
```
jams
  id              UUID PRIMARY KEY
  tenant_id       UUID NOT NULL REFERENCES tenants(id)
  name            VARCHAR(255) NOT NULL
  slug            VARCHAR(255) NOT NULL
  theme           VARCHAR(255)
  description     TEXT
  rules           TEXT                             -- markdown
  status          ENUM('draft','submissions_open','voting_open','completed','cancelled')
  submission_start TIMESTAMPTZ NOT NULL
  submission_end  TIMESTAMPTZ NOT NULL
  voting_start    TIMESTAMPTZ
  voting_end      TIMESTAMPTZ
  max_submissions INT
  created_by      UUID NOT NULL
  created_at      TIMESTAMPTZ NOT NULL
  updated_at      TIMESTAMPTZ NOT NULL
  UNIQUE(tenant_id, slug)

jam_submissions
  id              UUID PRIMARY KEY
  jam_id          UUID NOT NULL REFERENCES jams(id)
  game_id         UUID NOT NULL REFERENCES games(id) -- links to a registered game with build
  developer_id    UUID NOT NULL REFERENCES players(id)
  title           VARCHAR(255)
  description     TEXT
  submitted_at    TIMESTAMPTZ NOT NULL

jam_votes
  id              UUID PRIMARY KEY
  submission_id   UUID NOT NULL REFERENCES jam_submissions(id)
  voter_id        UUID NOT NULL REFERENCES players(id)
  overall         INT NOT NULL CHECK(overall BETWEEN 1 AND 5)
  fun             INT CHECK(fun BETWEEN 1 AND 5)
  creativity      INT CHECK(creativity BETWEEN 1 AND 5)
  technical       INT CHECK(technical BETWEEN 1 AND 5)
  theme_fit       INT CHECK(theme_fit BETWEEN 1 AND 5)
  comment         TEXT
  voted_at        TIMESTAMPTZ NOT NULL
  UNIQUE(submission_id, voter_id)                   -- one vote per person per submission

jam_results                                         -- materialized after voting closes
  submission_id   UUID PRIMARY KEY REFERENCES jam_submissions(id)
  rank            INT NOT NULL
  bayesian_score  DECIMAL(5,3)
  vote_count      INT
  avg_overall     DECIMAL(3,2)
  avg_fun         DECIMAL(3,2)
  avg_creativity  DECIMAL(3,2)
  avg_technical   DECIMAL(3,2)
  avg_theme_fit   DECIMAL(3,2)
```

**API Surface:**
```
POST   /api/v1/jams
GET    /api/v1/jams
GET    /api/v1/jams/:id
PUT    /api/v1/jams/:id
POST   /api/v1/jams/:id/open-submissions
POST   /api/v1/jams/:id/open-voting
POST   /api/v1/jams/:id/close
POST   /api/v1/jams/:id/cancel
POST   /api/v1/jams/:id/submissions                -- submit a game
GET    /api/v1/jams/:id/submissions
GET    /api/v1/jams/:id/submissions/:subId
POST   /api/v1/jams/:id/submissions/:subId/vote    -- cast vote
GET    /api/v1/jams/:id/results                     -- final rankings
```

---

### FR-10: Jam-to-Tournament Conversion

**Priority:** P0 (Core Differentiator #2)

**Description:** One-click conversion of a jam submission into a fully configured tournament.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-10.1 | As an organizer, I can convert any jam submission into a tournament with one click | P0 |
| US-10.2 | As the system, conversion pre-fills tournament with the submission's game, title, and description | P0 |
| US-10.3 | As an organizer, I can create a "seasonal circuit" where top N jam winners auto-qualify | P2 |

**Acceptance Criteria (US-10.1):**
- `POST /api/v1/jams/:jamId/submissions/:subId/convert` creates a tournament
- Tournament pre-filled with: `game_id` from submission, `name` = "submission.title Tournament", `status` = draft
- Organizer can edit all fields before publishing
- Returns the created tournament ID

**API Surface:**
```
POST   /api/v1/jams/:jamId/submissions/:subId/convert   -- returns tournament object
```

---

### FR-11: Payment Integration

**Priority:** P0

**Description:** Dual-gateway payment system (Razorpay for India, Stripe for international) supporting tournament entry fees, subscription billing, and prize disbursement.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-11.1 | As a player, I can pay tournament entry fees via UPI, cards, or netbanking | P0 |
| US-11.2 | As a tenant admin, I can subscribe to a paid plan (Pro/Business) | P0 |
| US-11.3 | As the system, I collect entry fees into escrow and distribute prizes to winners | P1 |
| US-11.4 | As the system, I auto-refund entry fees when a tournament is cancelled | P1 |
| US-11.5 | As a tenant admin, I can view a payment/transaction dashboard | P1 |

**Payment Routing Logic:**
- UPI / Netbanking / Indian wallets → Razorpay
- International cards / Apple Pay / Google Pay → Stripe
- Indian cards → Razorpay (lower fees, higher success rate domestically)
- Fallback: if primary gateway fails, retry on secondary

**Acceptance Criteria (US-11.1):**
- Tournament registration page shows entry fee and supported payment methods
- Razorpay Checkout opens for Indian payment methods
- On successful payment, webhook confirms → registration status set to `registered`
- On payment failure, registration not created
- Transaction recorded in internal ledger with gateway reference ID

**Data Model — Transactions:**
```
transactions
  id              UUID PRIMARY KEY
  tenant_id       UUID NOT NULL
  type            ENUM('entry_fee','subscription','payout','refund')
  amount          BIGINT NOT NULL                  -- in paise
  currency        VARCHAR(3) DEFAULT 'INR'
  status          ENUM('pending','completed','failed','refunded')
  gateway         ENUM('razorpay','stripe')
  gateway_ref     VARCHAR(255)                     -- gateway transaction/order ID
  gateway_payload JSONB                            -- raw webhook payload
  player_id       UUID                             -- who paid
  tournament_id   UUID                             -- what for
  created_at      TIMESTAMPTZ NOT NULL
  updated_at      TIMESTAMPTZ NOT NULL

  INDEX(tenant_id, type, status)
  INDEX(gateway_ref)
```

**API Surface:**
```
POST   /api/v1/payments/tournament-entry            -- create order for entry fee
POST   /api/v1/payments/subscription                 -- create subscription order
POST   /api/v1/webhooks/razorpay                     -- Razorpay webhook receiver
POST   /api/v1/webhooks/stripe                       -- Stripe webhook receiver
GET    /api/v1/payments/transactions                  -- admin: transaction list
GET    /api/v1/payments/transactions/:id              -- admin: transaction detail
```

---

### FR-12: Admin Dashboard

**Priority:** P0

**Description:** Tenant-scoped administration interface for managing games, tournaments, jams, players, and viewing platform metrics.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-12.1 | As a tenant admin, I see an overview dashboard with key metrics | P0 |
| US-12.2 | As a tenant admin, I can CRUD games, tournaments, and jams from the dashboard | P0 |
| US-12.3 | As a tenant admin, I can manage users and their roles within my tenant | P0 |
| US-12.4 | As a tenant admin, I can configure tenant branding (logo, colors, domain) from the dashboard | P0 |
| US-12.5 | As a tenant admin, I can view and export transaction history | P1 |

**Dashboard Metrics (Overview Page):**
- Active games count
- Active tournaments (in_progress)
- Total registered players
- Revenue this month (entry fees + subscriptions)
- Active jam count
- Recent activity feed (last 10 events)

**Frontend Pages:**
```
/admin                           -- Dashboard overview
/admin/games                     -- Game list + CRUD
/admin/games/:id                 -- Game detail + build management
/admin/tournaments               -- Tournament list + CRUD
/admin/tournaments/:id           -- Tournament detail + bracket management
/admin/jams                      -- Jam list + CRUD
/admin/jams/:id                  -- Jam detail + submissions + results
/admin/players                   -- Player list + role management
/admin/settings                  -- Tenant branding + API keys + plan
/admin/payments                  -- Transaction history (P1)
```

---

### FR-13: ArenaForge CLI

**Priority:** P1

**Description:** Command-line tool for developers to upload games and create tournaments without leaving the terminal.

**User Stories:**

| ID | Story | Priority |
|----|-------|----------|
| US-13.1 | As a developer, I can authenticate via `arenaforge login` | P1 |
| US-13.2 | As a developer, I can upload a game build via `arenaforge deploy ./build` | P1 |
| US-13.3 | As a developer, I can create a tournament via `arenaforge tournament create` | P1 |

**CLI Commands:**
```bash
arenaforge login                              # Authenticate with API key or email/password
arenaforge games list                         # List my games
arenaforge games create --name "My Game"      # Register a new game
arenaforge deploy ./build --game <id>         # Upload WebGL build zip
arenaforge tournaments create --game <id> --format single_elim --max 32
arenaforge tournaments list
arenaforge status                             # Show current auth + tenant info
```

**Implementation:** Node.js CLI (published as `@arenaforge/cli` npm package), uses the same REST API.

---

## 4. Non-Functional Requirements

### NFR-01: Performance

| Metric | Target | Measurement |
|--------|--------|-------------|
| API response time (p95) | < 200ms | Measured at API gateway |
| API response time (p99) | < 500ms | Measured at API gateway |
| WebSocket message delivery | < 100ms | From score submit to bracket update on client |
| Game build load time | < 5 seconds | First meaningful paint (50th percentile connection) |
| Leaderboard query (top 100) | < 50ms | Redis ZRANGE |
| Concurrent WebSocket connections | 10,000+ per instance | Load tested |
| Tournament bracket generation | < 2 seconds | For 1024 participants |

### NFR-02: Scalability

| Aspect | Requirement |
|--------|-------------|
| Horizontal scaling | API server is stateless; scale by adding instances behind load balancer |
| Database | Read replicas for query-heavy paths (leaderboards, brackets); write to primary |
| WebSocket | Redis Pub/Sub for cross-instance message fan-out |
| Object storage | CDN in front of S3/MinIO for game build delivery |
| Target | Support 100 concurrent tournaments with 500 players each without degradation |

### NFR-03: Security

| Requirement | Implementation |
|-------------|---------------|
| Authentication | JWT with RS256 signing (configurable to HS256 for dev) |
| Authorization | RBAC enforced at middleware layer, not per-handler |
| Tenant isolation | Every DB query includes `tenant_id` — tested in CI |
| Input validation | Struct validation on all request DTOs (go-playground/validator) |
| SQL injection | Parameterized queries only — no string concatenation in SQL |
| XSS | CSP headers on game player iframe; React's default escaping |
| CSRF | SameSite cookies + CORS origin whitelist |
| Rate limiting | Per-tenant, per-endpoint rate limits (Fiber middleware) |
| Secrets | Never in code; env vars or secret manager |
| Game build isolation | iframe sandbox attributes + separate origin |
| Payment security | PCI DSS via Razorpay/Stripe (no card data touches our server) |

### NFR-04: Reliability

| Requirement | Target |
|-------------|--------|
| Uptime SLA | 99.9% (3-nines) for SaaS deployment |
| Health endpoints | `/healthz` (liveness), `/readyz` (readiness) |
| Graceful shutdown | Drain in-flight requests on SIGTERM (30s timeout) |
| Database migrations | Zero-downtime; backward-compatible schema changes only |
| Data durability | PostgreSQL with WAL; Redis with AOF persistence |
| Backup | Daily automated DB backups with 30-day retention |

### NFR-05: Observability

| Layer | Tool | What |
|-------|------|------|
| Logging | zerolog (structured JSON) | All requests, errors, business events |
| Tracing | OpenTelemetry → Jaeger/Tempo | Distributed request tracing across services |
| Metrics | OpenTelemetry → Prometheus | Request rate, latency histograms, error rates |
| Dashboards | Grafana | API health, tournament activity, payment success rates |
| Alerting | Grafana Alerting / PagerDuty | Error rate > 5%, p99 > 2s, health check failures |

### NFR-06: Responsive UI

| Breakpoint | Target | Layout |
|------------|--------|--------|
| xs (0-599px) | Mobile portrait | Single column, bottom nav, stacked cards |
| sm (600-899px) | Mobile landscape / small tablet | Single column, collapsible sidebar |
| md (900-1199px) | Tablet | Sidebar + content area |
| lg (1200-1535px) | Desktop | Full sidebar + content + side panel |
| xl (1536px+) | Large desktop | Same as lg with wider content |

- MUI breakpoints with mobile-first approach (base styles for mobile, `theme.breakpoints.up()` for larger)
- Touch targets minimum 44x44px on mobile
- Game player iframe: full viewport width on mobile, constrained on desktop
- All data tables: horizontal scroll on mobile, full columns on desktop

### NFR-07: Database Agnosticism

| Requirement | Detail |
|-------------|--------|
| Supported dialects | PostgreSQL (primary), MySQL, SQLite (testing) |
| Abstraction layer | Dialect interface for SQL syntax differences |
| No ORM | Raw SQL with sqlx for type-safe mapping |
| Migrations | SQL files per dialect, managed by golang-migrate |
| Testing | SQLite in-memory for unit tests; PostgreSQL for integration tests |
| DB-specific features | Available conditionally (e.g., RLS only when `SupportsRLS() == true`) |

### NFR-08: Cloud-Native

| Requirement | Detail |
|-------------|--------|
| 12-factor compliance | Config from env vars, stateless processes, port binding, logs to stdout |
| Containerized | Multi-stage Docker builds (Go: ~15MB, React: nginx ~25MB) |
| Orchestration-ready | Health probes, graceful shutdown, no local state |
| Config management | Viper (env > yaml > defaults), `AF_` prefix for all env vars |
| Secret management | Support for env vars, file-mounted secrets, future vault integration |

---

## 5. Data Model

**Complete ERD Summary:**

```
tenants (1) ──── (N) games
tenants (1) ──── (N) players
tenants (1) ──── (N) teams
tenants (1) ──── (N) tournaments
tenants (1) ──── (N) jams

games (1) ──── (N) game_builds
games (1) ──── (N) tournaments
games (1) ──── (N) jam_submissions

players (1) ──── (N) team_members
players (1) ──── (N) tournament_registrations
players (1) ──── (N) jam_submissions
players (1) ──── (N) jam_votes
players (1) ──── (N) transactions

teams (1) ──── (N) team_members
teams (1) ──── (N) tournament_registrations

tournaments (1) ──── (N) tournament_registrations
tournaments (1) ──── (N) matches
tournaments (1) ──── (1) leaderboard (materialized in Redis + DB)

jams (1) ──── (N) jam_submissions
jam_submissions (1) ──── (N) jam_votes
jam_submissions (1) ──── (1) jam_results

Every table (except tenants) has tenant_id with index.
Shared mode: WHERE tenant_id = ? on every query.
Dedicated mode: separate database per tenant, tenant_id still present for portability.
```

---

## 6. API Contract Summary

**Base URL:** `/api/v1`

**Auth Header:** `Authorization: Bearer <jwt>`

**Tenant Header:** `X-Tenant-ID: <uuid>` (or resolved from subdomain)

**Standard Response Envelope:**
```json
// Success
{
  "data": { ... },
  "meta": { "page": 1, "limit": 20, "total": 150 }
}

// Error
{
  "error": {
    "code": "TOURNAMENT_NOT_FOUND",
    "message": "Tournament with ID xyz not found",
    "details": {}
  }
}
```

**Standard HTTP Status Codes:**
- 200: Success
- 201: Created
- 204: Deleted (no content)
- 400: Bad Request (validation error)
- 401: Unauthorized (missing/invalid token)
- 403: Forbidden (insufficient role)
- 404: Not Found
- 409: Conflict (duplicate)
- 422: Unprocessable Entity (business rule violation)
- 429: Too Many Requests (rate limited)
- 500: Internal Server Error

**Pagination (cursor-based preferred, offset supported):**
```
GET /api/v1/tournaments?limit=20&offset=0
GET /api/v1/tournaments?limit=20&cursor=<last_id>
```

---

## 7. WebSocket Events

**Connection:** `ws://host/ws?token=<jwt>&tenant=<id>`

**Event Format:**
```json
{
  "event": "bracket.update",
  "payload": { ... },
  "timestamp": "2026-03-08T10:30:00Z"
}
```

**Events:**

| Event | Direction | Payload | Trigger |
|-------|-----------|---------|---------|
| `bracket.update` | Server → Client | `{tournamentId, matchId, round, winner, scores}` | Match completed |
| `leaderboard.update` | Server → Client | `{scope, scopeId, entries: [{rank, playerId, score}]}` | Score submitted |
| `tournament.status` | Server → Client | `{tournamentId, oldStatus, newStatus}` | Status transition |
| `match.ready` | Server → Client | `{matchId, participants, gameUrl}` | Match ready to play |
| `score.submitted` | Server → Client | `{matchId, playerId, score}` | Player submits score |
| `jam.submission` | Server → Client | `{jamId, submissionId, title}` | New jam submission |

**Subscriptions (client-initiated):**
```json
{ "action": "subscribe", "channel": "tournament:<id>" }
{ "action": "subscribe", "channel": "leaderboard:<gameId>" }
{ "action": "subscribe", "channel": "jam:<id>" }
{ "action": "unsubscribe", "channel": "tournament:<id>" }
```

---

## 8. Release Roadmap

### MVP (v1.0) — Weeks 1-20

| Week | Sprint | Deliverables |
|------|--------|-------------|
| 1-2 | Sprint 1 | Project setup, Docker Compose, DB schema, auth (register/login/JWT) |
| 3-4 | Sprint 2 | Tenant management, tenant middleware, branding API |
| 5-6 | Sprint 3 | Game registration, build upload, object storage integration |
| 7-8 | Sprint 4 | In-browser game player (iframe + postMessage), SDK v0.1 |
| 9-10 | Sprint 5 | Tournament engine (single elim + round robin), bracket generation |
| 11-12 | Sprint 6 | Tournament registration, match scoring, auto-advance, WebSocket events |
| 13-14 | Sprint 7 | Leaderboard system (Redis), game jam engine (create, submit, vote, Bayesian scoring) |
| 15-16 | Sprint 8 | Jam-to-tournament conversion, Razorpay payment integration (entry fees) |
| 17-18 | Sprint 9 | Admin dashboard (React), player profiles, team management |
| 19-20 | Sprint 10 | Integration testing, bug fixes, SDK polish, deploy to staging |

### v1.1 — Weeks 21-28

- Unity WebGL SDK
- Stripe international payments
- Server-side score validation (anti-cheat v1)
- White-label advanced theming
- Embeddable widgets
- Double elimination bracket
- ArenaForge CLI (P1)

### v1.2 — Weeks 29-36

- Cross-game championships
- WebXR AR/VR in-browser play
- OBS overlay generator
- Godot / Babylon.js SDK adapters
- PWA + push notifications

### v2.0 — Months 9-14

- On-premises deployment (Helm charts)
- Advanced anti-cheat with replay verification
- React Native shell app
- Native mobile SDK (Kotlin/Swift)
- Swiss bracket format

---

## 9. Out of Scope (Explicit)

These are deliberately excluded from ArenaForge. They define the niche boundary.

| Feature | Reason | Alternative |
|---------|--------|-------------|
| Native PC/console tournaments | Kernel-level anti-cheat needed | FACEIT, ESEA |
| Game publishing/distribution | We host for competition, not discovery | heyVR, itch.io, Steam |
| Streaming/broadcasting | Commodity infrastructure | Twitch, YouTube Gaming |
| Team communication | Chat is not our product | Discord |
| AAA publisher partnerships | Enterprise sales cycle | start.gg, Battlefy |
| Matchmaking-as-a-service | Already exists for WebXR | heyVR Arena |
| In-game monetization (skins, IAP) | Different business model | heyVR, Unity IAP |
| Player coaching/training | Different market | Metafy, ProGuides |
| Betting/wagering | Regulatory complexity | Specialized platforms |
| Game discovery feed | Distribution, not competition | Partner with heyVR |

---

## 10. Acceptance Criteria Template

Use this template for every user story during sprint planning:

```markdown
### US-XX.X: [Story Title]

**As a** [persona],
**I want to** [action],
**So that** [outcome].

**Acceptance Criteria:**

- [ ] GIVEN [precondition] WHEN [action] THEN [result]
- [ ] GIVEN [precondition] WHEN [action] THEN [result]
- [ ] Error case: GIVEN [bad input] WHEN [action] THEN [error response]

**API Endpoint:** `METHOD /api/v1/path`

**Request:**
```json
{ "field": "value" }
```

**Response (Success):**
```json
{ "data": { ... } }
```

**Response (Error):**
```json
{ "error": { "code": "...", "message": "..." } }
```

**Dependencies:** [list any blocked-by items]
**Estimated Effort:** [S/M/L/XL]
```