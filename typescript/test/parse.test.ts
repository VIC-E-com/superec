import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import {
  canonicalize,
  digest,
  inspect,
  parse,
  ValidationError,
} from "../src/index.js";

const repositoryRoot = join(import.meta.dirname, "..", "..", "..");

function fixture(...segments: string[]): string {
  return readFileSync(join(repositoryRoot, ...segments), "utf8");
}

// Cross-implementation proof: every Go-generated document must verify with
// the TypeScript digest, byte for byte.
test("parses and verifies every shipped valid document", () => {
  const documents = [
    ["conformance", "valid", "minimal-workspace.superec"],
    ["examples", "payments.workspace.superec"],
    ["examples", "real-projects", "hermes-agent", "hermes-agent.superec"],
  ] as const;
  for (const segments of documents) {
    const document = parse(fixture(...segments));
    assert.equal(digest(document), document.integrity.digest, segments.join("/"));
    const summary = inspect(document);
    assert.equal(summary.valid, true);
    assert.equal(summary.specVersion, "0.1.0");
  }
  const hermes = parse(fixture("examples", "real-projects", "hermes-agent", "hermes-agent.superec"));
  assert.equal(inspect(hermes).resources, 46);
  assert.equal(inspect(hermes).relationships, 85);
  assert.equal(inspect(hermes).findings, 2);
});

test("rejects the tampered conformance document", () => {
  assert.throws(
    () => parse(fixture("conformance", "invalid", "tampered-integrity.superec")),
    (error: unknown) => {
      assert.ok(error instanceof ValidationError);
      assert.equal(error.code, "integrity");
      return true;
    },
  );
});

test("rejects corruption, encoding, size, duplicate, and trailing data", () => {
  const valid = fixture("conformance", "valid", "minimal-workspace.superec");
  const tampered = valid.replace("Payments", "Changed!");
  const cases: Array<[string, string | Uint8Array, string]> = [
    ["empty", "", "json"],
    ["utf8", new Uint8Array([0xff, 0xfe]), "encoding"],
    ["oversize", "x".repeat(8 * 1024 * 1024 + 1), "size"],
    ["duplicate", '{"format":"SUPEREC","format":"SUPEREC"}', "json"],
    ["trailing", valid + " {}", "json"],
    ["tampered", tampered, "integrity"],
    ["unknown member", valid.replace('"format": "SUPEREC"', '"format": "SUPEREC", "unknown": true'), "json"],
    ["not json", "nope", "json"],
    ["not object", "[1,2]", "json"],
  ];
  for (const [name, input, code] of cases) {
    assert.throws(
      () => parse(input),
      (error: unknown) => {
        assert.ok(error instanceof ValidationError, name);
        assert.equal(error.code, code, name);
        return true;
      },
      name,
    );
  }
});

test("accepts bytes and rejects null input", () => {
  const valid = fixture("conformance", "valid", "minimal-workspace.superec");
  const document = parse(new TextEncoder().encode(valid));
  assert.equal(document.workspace.name, "Payments architecture");
  assert.throws(() => parse(new Uint8Array(0)), /document is empty/);
  assert.throws(() => digest(null as never), /document is required/);
  assert.equal(inspect(null).valid, false);
});

test("digest removes integrity instead of hashing an empty integrity object", () => {
  const document = JSON.parse(
    fixture("conformance", "valid", "minimal-workspace.superec"),
  );
  const actual = digest(document);
  const { integrity: _integrity, ...withoutIntegrity } = document;
  const expected = "sha256:" + createHash("sha256")
    .update(canonicalize(withoutIntegrity), "utf8")
    .digest("hex");
  const legacy = "sha256:" + createHash("sha256")
    .update(canonicalize({
      ...document,
      integrity: { algorithm: "", canonicalization: "", scope: "", digest: "" },
    }), "utf8")
    .digest("hex");
  assert.equal(actual, expected);
  assert.notEqual(actual, legacy);
});
