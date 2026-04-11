import { apiRequest } from '../api';

export async function gamesListCommand(): Promise<void> {
  try {
    const result = await apiRequest('GET', '/games');
    const games = result.items ?? result;
    if (!Array.isArray(games) || games.length === 0) {
      console.log('No games found.');
      return;
    }
    console.log('\nGames:');
    console.log('-'.repeat(60));
    for (const game of games) {
      console.log(`  ${game.title} (${game.slug}) — ${game.status}`);
      console.log(`    ID: ${game.id}`);
    }
  } catch (err: any) {
    console.error('Error:', err.message);
    process.exit(1);
  }
}

export async function gamesCreateCommand(args: string[]): Promise<void> {
  const nameIdx = args.indexOf('--name');
  if (nameIdx === -1 || !args[nameIdx + 1]) {
    console.error('Usage: arenaforge games create --name "My Game"');
    process.exit(1);
  }
  const name = args[nameIdx + 1];

  try {
    const result = await apiRequest('POST', '/games', {
      title: name,
      genre: ['casual'],
      platform_tags: ['html5_2d'],
    });
    console.log(`Game created: ${result.title || result.id}`);
    console.log(`  ID: ${result.id}`);
  } catch (err: any) {
    console.error('Error:', err.message);
    process.exit(1);
  }
}
