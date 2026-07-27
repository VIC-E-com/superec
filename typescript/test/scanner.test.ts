import assert from "node:assert/strict";
import { test } from "node:test";
import { rejectDuplicateMembers } from "../src/scanner.js";

test("accepts well-formed JSON", () => {
  for (const input of [
    "{}",
    "[]",
    '{"a":1,"b":[true,false,null,"x",{"c":[1.5,-2,3e4]}]}',
    ' { "a" : "\\u0041\\n\\t" } ',
    "[-0.5e+10]",
  ]) {
    rejectDuplicateMembers(input);
  }
});

test("rejects duplicate members at every depth", () => {
  assert.throws(() => rejectDuplicateMembers('{"a":1,"a":2}'), /duplicate JSON member/);
  assert.throws(() => rejectDuplicateMembers('{"a":{"b":1,"b":2}}'), /duplicate JSON member/);
  assert.throws(() => rejectDuplicateMembers('[{"a":1,"a":2}]'), /duplicate JSON member/);
});

test("rejects trailing data and malformed JSON", () => {
  for (const input of [
    "{} {}",
    "[] x",
    "{",
    "[",
    '{"a"}',
    '{"a":}',
    "{a:1}",
    '[1 2]',
    '{"a":1,}',
    '"unterminated',
    '"bad \\q escape"',
    '"bad \\u12 escape"',
    '"raw\nnewline"',
    "tru",
    "nulL",
    "x",
    '{"a":01}',
  ]) {
    assert.throws(() => rejectDuplicateMembers(input), /./, input);
  }
});

test("rejects nesting beyond 64 levels", () => {
  // A value at depth 65 violates the bound; containers alone at depth 64 do not.
  const tooDeep = "[".repeat(65) + "1" + "]".repeat(65);
  assert.throws(() => rejectDuplicateMembers(tooDeep), /nesting exceeds 64 levels/);
  const allowed = "[".repeat(64) + "1" + "]".repeat(64);
  rejectDuplicateMembers(allowed);
});
