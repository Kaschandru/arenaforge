import * as fs from 'fs';
import * as path from 'path';
import * as http from 'http';
import * as https from 'https';
import { URL } from 'url';
import { loadConfig } from '../config';

export async function deployCommand(args: string[]): Promise<void> {
  const buildPath = args[0];
  const gameIdx = args.indexOf('--game');
  const gameId = gameIdx !== -1 ? args[gameIdx + 1] : undefined;

  if (!buildPath || !gameId) {
    console.error('Usage: arenaforge deploy ./build.zip --game <id>');
    process.exit(1);
  }

  const filePath = path.resolve(buildPath);
  if (!fs.existsSync(filePath)) {
    console.error(`File not found: ${filePath}`);
    process.exit(1);
  }

  console.log(`Uploading ${path.basename(filePath)} for game ${gameId}...`);

  const config = loadConfig();
  const url = new URL(`/games/${gameId}/builds`, config.apiUrl);
  const isHttps = url.protocol === 'https:';
  const mod = isHttps ? https : http;

  const boundary = '----ArenaForge' + Date.now();
  const fileContent = fs.readFileSync(filePath);
  const fileName = path.basename(filePath);

  const bodyParts: Buffer[] = [];
  bodyParts.push(Buffer.from(`--${boundary}\r\nContent-Disposition: form-data; name="build"; filename="${fileName}"\r\nContent-Type: application/zip\r\n\r\n`));
  bodyParts.push(fileContent);
  bodyParts.push(Buffer.from(`\r\n--${boundary}\r\nContent-Disposition: form-data; name="version"\r\n\r\n1.0.0`));
  bodyParts.push(Buffer.from(`\r\n--${boundary}--\r\n`));
  const body = Buffer.concat(bodyParts);

  const headers: Record<string, string> = {
    'Content-Type': `multipart/form-data; boundary=${boundary}`,
    'Content-Length': body.length.toString(),
  };
  if (config.token) headers['Authorization'] = `Bearer ${config.token}`;
  if (config.tenantId) headers['X-Tenant-ID'] = config.tenantId;

  return new Promise((resolve, reject) => {
    const req = mod.request(url, { method: 'POST', headers }, (res) => {
      let data = '';
      res.on('data', (chunk) => (data += chunk));
      res.on('end', () => {
        if (res.statusCode && res.statusCode >= 200 && res.statusCode < 300) {
          console.log('Build uploaded successfully!');
          try {
            const result = JSON.parse(data);
            console.log(`  Build ID: ${result.id}`);
            console.log(`  Version: ${result.version}`);
          } catch {}
        } else {
          console.error(`Upload failed (${res.statusCode}): ${data}`);
        }
        resolve();
      });
    });
    req.on('error', (err) => {
      console.error('Upload error:', err.message);
      reject(err);
    });
    req.write(body);
    req.end();
  });
}
