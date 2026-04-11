export interface DashboardMetrics {
  activeGames: number;
  activeTournaments: number;
  totalPlayers: number;
  revenueThisMonth: number;
  activeJams: number;
  recentActivity: ActivityEvent[];
}

export interface ActivityEvent {
  id: string;
  type: string;
  description: string;
  timestamp: string;
}
