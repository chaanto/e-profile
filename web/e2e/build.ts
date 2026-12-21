// Builds plaguin and the site once, before the workers start their own copies of both.
import { exec } from 'node:child_process';
import { promisify } from 'node:util';
import { HOST_DIR, WEB_DIR } from './backend.ts';

const run = promisify(exec);

export default async function build(): Promise<void> {
  const goEnv = { ...process.env, GOFLAGS: '-mod=mod' };
  // The site reads its real values when it starts; the build only checks that they are set
  const siteEnv = { ...process.env, PLAGUIN_URL: 'http://unset.invalid', PLAGUIN_BACKEND_KEY: 'unset' };
  await Promise.all([
    run('go build -o bin/ ./cmd/server github.com/chaanto/plaguin/sdk/cmd/plaguin', { cwd: HOST_DIR, env: goEnv }),
    run('npx vite build', { cwd: WEB_DIR, env: siteEnv }),
  ]);
}
