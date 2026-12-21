// Starts plaguin with the portfolio app on a fresh database, and does there what Charlie does by
// hand once: sets the mail address, offers the content to API keys and creates the site's key.
import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { createHmac } from 'node:crypto';
import { once } from 'node:events';
import { mkdirSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

export const HOST_DIR = fileURLToPath(new URL('./host', import.meta.url));
export const WEB_DIR = fileURLToPath(new URL('..', import.meta.url));
const ADMIN = { username: 'e2e', password: 'e2e-throwaway-password' };
const POSTGRES = { host: '127.0.0.1', port: 5439, user: 'postgres' };
const FIRST_PORT = 18090;
const START_TIMEOUT_MS = 20_000;
const KEY_PERMISSIONS = ['messages.send', 'inbox.read', 'photo.read', 'roles.read', 'role_projects.read', 'events.read', 'cards.read', 'skill_groups.read', 'certificates.read', 'profile.read'];
// Mail goes to a port nothing listens on: the app then queues each email, and no test sends one.
const SETTINGS = {
  'portfolio.owner_email': 'owner@example.com',
  'core.mail_host': '127.0.0.1',
  'core.mail_port': '9',
  'core.mail_from': 'Portfolio <site@example.com>',
  'core.mail_tls': 'none',
};

/** A session of Charlie's, signed in to the backoffice's API. */
export class Admin {
  private cookie = '';
  private readonly url: string;

  constructor(url: string) {
    this.url = url;
  }

  async send(method: string, path: string, body?: unknown): Promise<Response> {
    const isForm = body instanceof FormData;
    const answer = await fetch(`${this.url}/api${path}`, {
      method,
      headers: { 'X-Requested-With': 'plaguin', Cookie: this.cookie, ...(!isForm && { 'Content-Type': 'application/json' }) },
      body: isForm ? body : body === undefined ? undefined : JSON.stringify(body),
    });
    if (!answer.ok) throw new Error(`${method} ${path} answered ${answer.status}: ${await answer.text()}`);
    const cookies = answer.headers.getSetCookie().map(cookie => cookie.split(';')[0]);
    if (cookies.length > 0) this.cookie = cookies.join('; ');
    return answer;
  }

  async get<Body>(path: string): Promise<Body> {
    return (await this.send('GET', path)).json() as Promise<Body>;
  }
}

/** The code an authenticator app shows for secret now (RFC 6238). */
function authenticatorCode(secret: string): string {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
  const bits = [...secret].map(letter => alphabet.indexOf(letter).toString(2).padStart(5, '0')).join('');
  const key = Buffer.from(bits.match(/.{8}/g)!.map(byte => parseInt(byte, 2)));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30_000)));
  const digest = createHmac('sha1', key).update(counter).digest();
  const offset = digest[digest.length - 1] & 0x0f;
  return String((digest.readUInt32BE(offset) & 0x7fffffff) % 1_000_000).padStart(6, '0');
}

/** One plaguin with the portfolio app, on a port and a throwaway database no other worker uses. */
export class Plaguin {
  readonly url: string;
  private readonly port: number;
  private readonly database: string;
  private readonly runDir: string;
  private server: ChildProcess | undefined;

  constructor(worker: number) {
    this.port = FIRST_PORT + worker;
    this.url = `http://127.0.0.1:${this.port}`;
    this.database = `portfolio_e2e_${worker}`;
    this.runDir = `${HOST_DIR}/run/${worker}`;
  }

  sql(statement: string, database = this.database): string {
    const { host, port, user } = POSTGRES;
    const args = [`postgres://${user}@${host}:${port}/${database}`, '-v', 'ON_ERROR_STOP=1', '-qAtc', statement];
    return execFileSync('psql', args, { encoding: 'utf8', stdio: 'pipe' }).trim();
  }

  /** Fills a fresh database with the demo content, and creates Charlie's account. */
  prepare(): void {
    this.sql(`DROP DATABASE IF EXISTS ${this.database} WITH (FORCE)`, 'postgres');
    this.sql(`CREATE DATABASE ${this.database}`, 'postgres');
    mkdirSync(this.runDir, { recursive: true });
    writeFileSync(`${this.runDir}/config.yaml`, this.config());
    this.run('server', 'migrate');
    this.run('plaguin', 'admin:create', ADMIN.username);
    this.sql("INSERT INTO core.apps (id, is_active) VALUES ('portfolio', true) ON CONFLICT (id) DO UPDATE SET is_active = true");
    this.run('server', 'demo');
  }

  async start(): Promise<void> {
    this.server = spawn(`${HOST_DIR}/bin/server`, { cwd: this.runDir, stdio: 'ignore' });
    await untilAnswers(this.url);
  }

  async stop(): Promise<void> {
    if (!this.server || this.server.exitCode !== null) return;
    const stopped = once(this.server, 'exit');
    this.server.kill();
    await stopped;
  }

  async signIn(): Promise<Admin> {
    const admin = new Admin(this.url);
    await admin.send('POST', '/auth/login', { login: ADMIN.username, password: ADMIN.password });
    return admin;
  }

  private run(program: 'server' | 'plaguin', ...args: string[]): void {
    execFileSync(`${HOST_DIR}/bin/${program}`, args, { cwd: this.runDir, stdio: 'pipe', env: { ...process.env, PLAGUIN_ADMIN_PASSWORD: ADMIN.password } });
  }

  private config(): string {
    return JSON.stringify({
      env: 'development',
      http: { port: this.port, trusted_proxies: ['127.0.0.1/32'] },
      database: { host: POSTGRES.host, port: POSTGRES.port, user: POSTGRES.user, migrate_user: POSTGRES.user, db_name: this.database, sslmode: 'disable' },
      session: { ttl: '12h', idle_timeout: '2h' },
      storage: { driver: 'local', local_root: './files', max_upload_bytes: 25 * 1024 * 1024 },
    });
  }
}

/** Waits until something answers at url. */
export async function untilAnswers(url: string): Promise<void> {
  for (const deadline = Date.now() + START_TIMEOUT_MS; Date.now() < deadline; ) {
    if (await fetch(url).then(answer => answer.ok, () => false)) return;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error(`nothing answered at ${url}`);
}

/** Creates the key the site runs with, and returns it. */
export async function createSiteKey(admin: Admin): Promise<string> {
  await admin.send('PUT', '/core/settings', SETTINGS);
  const offered = await admin.get<{ name: string }[]>('/core/api-exposure');
  for (const { name } of offered) await admin.send('PUT', '/core/api-exposure', { name, exposed: true });
  const { secret } = (await (await admin.send('POST', '/account/authenticator/setup')).json()) as { secret: string };
  await admin.send('POST', '/account/authenticator/confirm', { code: authenticatorCode(secret) });
  const permissions = KEY_PERMISSIONS.map(permission => `portfolio.${permission}`);
  const created = await admin.send('POST', '/core/api-keys', { name: 'Site', kind: 'backend', permissions });
  return ((await created.json()) as { key: string }).key;
}
