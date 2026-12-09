import { z } from "zod";

const errorBodySchema = z.object({ code: z.string() });
// つながらない・答えが JSON でない・形が合わない
const unavailable = "RELAY_UNAVAILABLE";

// 取り次ぎ役の /pub/ の失敗。code は取り次ぎ役の答えの code か RELAY_UNAVAILABLE
export class PubError extends Error {
  readonly code: string;

  constructor(code: string) {
    super(code);
    this.name = "PubError";
    this.code = code;
  }
}

async function send(path: string, init: RequestInit): Promise<Response> {
  try {
    return await fetch(`/pub/${path}`, init);
  } catch {
    throw new PubError(unavailable);
  }
}

async function readBody(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return undefined;
  }
}

// /pub/ を呼ぶのはこの関数だけ。答えは形を確かめてから返す
export async function requestPub<T>(path: string, schema: z.ZodType<T>, init: RequestInit = {}): Promise<T> {
  const response = await send(path, init);
  const body = await readBody(response);
  if (!response.ok) {
    const error = errorBodySchema.safeParse(body);
    throw new PubError(error.success ? error.data.code : unavailable);
  }
  const parsed = schema.safeParse(body);
  if (!parsed.success) {
    throw new PubError(unavailable);
  }
  return parsed.data;
}
