import * as readline from 'readline';
import { apiRequest } from '../api';
import { loadConfig, saveConfig } from '../config';

function prompt(question: string, hidden = false): Promise<string> {
  const rl = readline.createInterface({ input: process.stdin, output: process.stdout });
  return new Promise((resolve) => {
    rl.question(question, (answer) => {
      rl.close();
      resolve(answer.trim());
    });
  });
}

export async function loginCommand(args: string[]): Promise<void> {
  const email = await prompt('Email: ');
  const password = await prompt('Password: ');

  try {
    const result = await apiRequest('POST', '/auth/login', { email, password });
    if (result.token) {
      const config = loadConfig();
      config.token = result.token;
      saveConfig(config);
      console.log('Login successful! Token saved.');
    } else {
      console.error('Login failed:', result.message || 'Unknown error');
      process.exit(1);
    }
  } catch (err: any) {
    console.error('Login failed:', err.message);
    process.exit(1);
  }
}
