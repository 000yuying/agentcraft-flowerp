import {readFileSync} from 'node:fs';
import {parseEnv} from 'node:util';

export const defaultPort = Number(readFileSync(new URL('../../backend/localport/default.txt', import.meta.url), 'utf8').trim());
export function localPort(env = process.env, file = new URL('../../backend/.env', import.meta.url)) {
 let values = {};
 try { values = parseEnv(readFileSync(file, 'utf8')); }
 catch (error) { if (error.code !== 'ENOENT') throw error; }
 const raw = env.APP_PORT ?? values.APP_PORT;
 const port = raw == null || raw === '' ? defaultPort : Number(raw);
 if (!/^\d+$/.test(String(raw == null || raw === '' ? port : raw)) || !Number.isInteger(port) || port < 1 || port > 65533) throw new Error('APP_PORT 必須介於 1 與 65533');
 return {port, url: `http://127.0.0.1:${port}`, devPort: port + 2};
}
