import { afterEach, expect, test, vi } from "vitest";
import { postVerdict } from "./reviewWrites";

afterEach(() => {
  vi.unstubAllGlobals();
});

/** Answers the next request with a status and a JSON body, and records it. */
function answer(status: number, body: unknown): Request[] {
  const sent: Request[] = [];
  vi.stubGlobal(
    "fetch",
    (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
      sent.push(new Request(input, init));
      return Promise.resolve(
        new Response(status === 204 ? null : JSON.stringify(body), { status }),
      );
    },
  );
  return sent;
}

test("a verdict is sent with its round and verdict and no note", async () => {
  const sent = answer(204, null);
  const outcome = await postVerdict("/api/reviews/7/decision", {
    round: 2,
    verdict: "approve",
  });
  expect(outcome.kind).toBe("ok");
  expect(await sent[0]?.json()).toEqual({ round: 2, verdict: "approve" });
});

test("a change request with no comment is refused with 422 and the sentence", async () => {
  answer(422, {
    message: "Requesting changes needs a comment. Add one on a line.",
  });
  const outcome = await postVerdict("/api/reviews/7/decision", {
    round: 1,
    verdict: "changes",
  });
  expect(outcome).toEqual({
    kind: "refused",
    status: 422,
    message: "Requesting changes needs a comment. Add one on a line.",
  });
});

test("any other refusal is a sentence for the failed line, not the refused bar", async () => {
  answer(409, { message: "This round was decided." });
  const outcome = await postVerdict("/api/reviews/7/decision", {
    round: 1,
    verdict: "approve",
  });
  expect(outcome).toMatchObject({ kind: "refused", status: 409 });
});
