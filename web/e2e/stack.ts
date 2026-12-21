import { spawn } from 'node:child_process';
import { test as base } from '@playwright/test';
import { createSiteKey, Plaguin, untilAnswers, WEB_DIR, type Admin } from './backend.ts';

const FIRST_SITE_PORT = 18100;
const FONTS = /fonts\.(googleapis|gstatic)\.com/;

/** The built site in front of a plaguin of its own, and what tests do behind the guest's back. */
export interface Stack {
  siteUrl: string;
  plaguin: Plaguin;
  admin: Admin;
  key: string;
  /** Saves count messages this month, each from its own guest and network. */
  messagesArrived: (count: number) => void;
  /** Moves every message two hours back, past the hourly limit. */
  messagesAged: () => void;
  savedMessages: () => number;
}

export const test = base.extend<{ emptyInbox: void }, { stack: Stack }>({
  stack: [
    async ({}, use, { parallelIndex }) => {
      const plaguin = new Plaguin(parallelIndex);
      const port = FIRST_SITE_PORT + parallelIndex;
      const siteUrl = `http://127.0.0.1:${port}`;
      let site: ReturnType<typeof spawn> | undefined;
      try {
        plaguin.prepare();
        await plaguin.start();
        const admin = await plaguin.signIn();
        const key = await createSiteKey(admin);
        const env = { ...process.env, PLAGUIN_URL: plaguin.url, PLAGUIN_BACKEND_KEY: key, PORT: String(port), HOST: '127.0.0.1', ORIGIN: siteUrl };
        site = spawn('node', ['build'], { cwd: WEB_DIR, stdio: 'ignore', env });
        await untilAnswers(siteUrl);
        await use({
          siteUrl,
          plaguin,
          admin,
          key,
          messagesArrived: count =>
            void plaguin.sql(`INSERT INTO portfolio.messages (id, name, email, text, network_address)
              SELECT uuidv7(), 'Guest ' || n, 'guest' || n || '@example.com', 'Hello', '198.51.100.' || n FROM generate_series(1, ${count}) n`),
          messagesAged: () => void plaguin.sql("UPDATE portfolio.messages SET created_at = created_at - interval '2 hours'"),
          savedMessages: () => Number(plaguin.sql('SELECT count(*) FROM portfolio.messages')),
        });
      } finally {
        site?.kill();
        await plaguin.stop();
      }
    },
    { scope: 'worker', timeout: 60_000 },
  ],
  emptyInbox: [
    async ({ stack }, use) => {
      stack.plaguin.sql('DELETE FROM portfolio.messages');
      await use();
    },
    { auto: true },
  ],
  baseURL: ({ stack }, use) => use(stack.siteUrl),
  context: async ({ context }, use) => {
    await context.route(FONTS, route => route.abort()); // Tests call no outside service
    await use(context);
  },
});
