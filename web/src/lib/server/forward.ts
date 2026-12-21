import { json } from '@sveltejs/kit';
import { askPortfolio } from './plaguin.ts';

const BAD_GATEWAY = 502;
const PASSED_ON = ['content-type'];

/** Passes a request on to the portfolio app and answers with its status and body, or 502 when it can't be reached. */
export async function forward(useCase: string, path: string, init?: RequestInit): Promise<Response> {
  try {
    const answer = await askPortfolio(path, init);
    const headers = PASSED_ON.flatMap(name => (answer.headers.has(name) ? [[name, answer.headers.get(name)!] as [string, string]] : []));
    return new Response(answer.body, { status: answer.status, headers });
  } catch (cause) {
    console.error(`${useCase}: the portfolio app could not be reached`, { path, cause });
    return json({ code: 'unavailable' }, { status: BAD_GATEWAY });
  }
}
