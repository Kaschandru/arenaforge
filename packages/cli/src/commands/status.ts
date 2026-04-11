import { loadConfig } from '../config';

export function statusCommand(): void {
  const config = loadConfig();
  console.log('\nArenaForge CLI Status:');
  console.log('-'.repeat(40));
  console.log(`  API URL:   ${config.apiUrl}`);
  console.log(`  Logged in: ${config.token ? 'Yes' : 'No'}`);
  console.log(`  Tenant ID: ${config.tenantId || 'Not set'}`);
}
