#!/usr/bin/env node

import { loginCommand } from './commands/login';
import { gamesListCommand, gamesCreateCommand } from './commands/games';
import { tournamentsListCommand, tournamentsCreateCommand } from './commands/tournaments';
import { statusCommand } from './commands/status';
import { deployCommand } from './commands/deploy';

const HELP = `
ArenaForge CLI v0.1.0

Usage: arenaforge <command> [options]

Commands:
  login                       Authenticate with email/password
  status                      Show current auth + tenant info
  games list                  List your games
  games create --name "Name"  Register a new game
  deploy ./build.zip --game <id>  Upload a WebGL build
  tournaments list            List tournaments
  tournaments create --game <id> [--format single_elimination] [--max 16] [--name "Name"]

Options:
  --help, -h    Show this help message
`;

async function main() {
  const args = process.argv.slice(2);
  const command = args[0];
  const subcommand = args[1];

  if (!command || command === '--help' || command === '-h') {
    console.log(HELP);
    process.exit(0);
  }

  switch (command) {
    case 'login':
      await loginCommand(args.slice(1));
      break;
    case 'status':
      statusCommand();
      break;
    case 'games':
      if (subcommand === 'list') await gamesListCommand();
      else if (subcommand === 'create') await gamesCreateCommand(args.slice(2));
      else { console.error(`Unknown subcommand: games ${subcommand}`); process.exit(1); }
      break;
    case 'tournaments':
      if (subcommand === 'list') await tournamentsListCommand();
      else if (subcommand === 'create') await tournamentsCreateCommand(args.slice(2));
      else { console.error(`Unknown subcommand: tournaments ${subcommand}`); process.exit(1); }
      break;
    case 'deploy':
      await deployCommand(args.slice(1));
      break;
    default:
      console.error(`Unknown command: ${command}`);
      console.log(HELP);
      process.exit(1);
  }
}

main().catch((err) => {
  console.error('Fatal error:', err.message);
  process.exit(1);
});
