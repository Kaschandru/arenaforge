import * as https from 'https';
import * as http from 'http';
import { URL } from 'url';
import { loadConfig } from './config';

export async function apiRequest(method: string, endpoint: string, body?: unknown): Promise<any> {
  const config = loadConfig();
  const url = new URL(endpoint, config.apiUrl);
  const isHttps = url.protocol === 'https:';
  const mod = isHttps ? https : http;

  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  };
  if (config.token) headers['Authorization'] = `Bearer ${config.token}`;
  if (config.tenantId) headers['X-Tenant-ID'] = config.tenantId;

  return new Promise((resolve, reject) => {
    const req = mod.request(url, { method, headers }, (res) => {
      let data = '';
      res.on('data', (chunk) => (data += chunk));
      res.on('end', () => {
        try {
          resolve(JSON.parse(data));
        } catch {
          resolve(data);
        }
      });
    });
    req.on('error', reject);
    if (body) req.write(JSON.stringify(body));
    req.end();
  });
}
