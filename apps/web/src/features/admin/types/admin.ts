export interface DashboardMetrics {
  activeGames: number;
  activeTournaments: number;
  totalPlayers: number;
  activeJams: number;
}

export interface AdminGame {
  id: string;
  title: string;
  slug: string;
  status: string;
  genre: string[];
  created_at: string;
}

export interface AdminTournament {
  id: string;
  name: string;
  status: string;
  bracket_type: string;
  max_players: number;
  created_at: string;
}

export interface AdminJam {
  id: string;
  name: string;
  status: string;
  theme: string;
  created_at: string;
}

export interface AdminPlayer {
  id: string;
  username: string;
  email: string;
  roles: string[];
  created_at: string;
}
