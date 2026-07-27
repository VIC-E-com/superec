import assert from "node:assert/strict";
import { test } from "node:test";
import { canonicalize, canonicalNumber, canonicalString } from "../src/index.js";

test("canonicalize matches the RFC 8785 contract", () => {
  // Same vector the Go SDK pins.
  assert.equal(
    canonicalize({ z: 0, a: "\b\t\n\f\r", "😀": true }),
    '{"a":"\\b\\t\\n\\f\\r\\u0001","z":0,"😀":true}',
  );
  // UTF-16 member ordering: "😀" (U+1F600, surrogates D83D DE00) sorts after
  // BMP keys by code unit.
  assert.equal(canonicalize({ "😀": 1, z: 2, a: 3 }), '{"a":3,"z":2,"😀":1}');
  assert.equal(canonicalize([1, "a", null, true, { b: [2] }]), '[1,"a",null,true,{"b":[2]}]');
  assert.equal(canonicalize({}), "{}");
  assert.equal(canonicalize([]), "[]");
});

test("canonicalNumber is ECMAScript Number::toString with -0 normalized", () => {
  assert.equal(canonicalNumber(0), "0");
  assert.equal(canonicalNumber(-0), "0");
  assert.equal(canonicalNumber(1.5), "1.5");
  assert.equal(canonicalNumber(1e21), "1e+21");
  assert.equal(canonicalNumber(0.000001), "0.000001");
  assert.equal(canonicalNumber(9007199254740991), "9007199254740991");
  assert.equal(canonicalNumber(-42), "-42");
  assert.throws(() => canonicalNumber(Number.NaN), /non-finite/);
  assert.throws(() => canonicalNumber(Number.POSITIVE_INFINITY), /non-finite/);
});

test("canonicalString escapes the minimal set and replaces lone surrogates", () => {
  assert.equal(canonicalString('a"b\\c'), '"a\\"b\\\\c"');
  assert.equal(canonicalString(""), '"\\u0007"');
  // DEL (0x7F) is not part of the JCS escape set; it passes through raw.
  assert.equal(canonicalString("x"), '"x"');
  assert.equal(canonicalString("abc"), '"abc"');
  assert.equal(canonicalString("😀"), '"😀"');
  // Lone surrogates become U+FFFD so output is always valid Unicode.
  assert.equal(canonicalString("\uD800"), '"�"');
  assert.equal(canonicalString("\uDC00"), '"�"');
  assert.equal(canonicalString("\uD800x"), '"�x"');
  assert.equal(canonicalString("\uD83D\uDE00"), '"😀"');
});

test("canonicalize rejects unsupported values", () => {
  assert.throws(() => canonicalize(undefined), /unsupported JSON value/);
  assert.throws(() => canonicalize(() => 1), /unsupported JSON value/);
  assert.throws(() => canonicalize(Symbol("x")), /unsupported JSON value/);
});
