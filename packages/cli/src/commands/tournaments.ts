import { apiRequest } from '../api';

export async function tournamentsListCommand(): Promise<void> {
  try {
    const result = await apiRequest('GET', '/tournaments');
    const tournaments = result.items ?? result;
    if (!Array.isArray(tournaments) || tournaments.length === 0) {
      console.log('No tournaments found.');
      return;
    }
    console.log('\nTournaments:');
    console.log('-'.repeat(60));
    for (const t of tournaments) {
      console.log(`  ${t.name} — ${t.status} (${t.bracket_type})`);
      console.log(`    ID: ${t.id}  Max: ${t.max_players}`);
    }
  } catch (err: any) {
    console.error('Error:', err.message);
    process.exit(1);
  }
}

export async function tournamentsCreateCommand(args: string[]): Promise<void> {
  const getArg = (flag: string): string | undefined => {
    const idx = args.indexOf(flag);
    return idx !== -1 ? args[idx + 1] : undefined;
  };

  const gameId = getArg('--game');
  const format = getArg('--format') || 'single_elimination';
  const maxPlayers = parseInt(getArg('--max') || '16', 10);
  const name = getArg('--name') || 'New Tournament';

  if (!gameId) {
    console.error('Usage: arenaforge tournaments create --game <id> [--format single_elimination] [--max 16] [--name "Name"]');
    process.exit(1);
  }

  try {
    const result = await apiRequest('POST', '/tournaments', {
      game_id: gameId,
      name,
      bracket_type: format,
      max_players: maxPlayers,
      start_at: new Date().toISOString(),
    });
    console.log(`Tournament created: ${result.name || result.id}`);
    console.log(`  ID: ${result.id}`);
  } catch (err: any) {
    console.error('Error:', err.message);
    process.exit(1);
  }
}
