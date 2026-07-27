import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { validate, ValidationError } from "../src/index.js";

const repositoryRoot = join(import.meta.dirname, "..", "..", "..");

type AnyRecord = Record<string, unknown>;

function validDocument(): AnyRecord {
  const text = readFileSync(join(repositoryRoot, "conformance", "valid", "minimal-workspace.superec"), "utf8");
  return JSON.parse(text) as AnyRecord;
}

function expectReject(name: string, mutate: (document: AnyRecord) => void, code: string): void {
  test(`rejects ${name}`, () => {
    const document = validDocument();
    mutate(document);
    assert.throws(
      () => validate(document),
      (error: unknown) => {
        assert.ok(error instanceof ValidationError, String(error));
        assert.equal(error.code, code, String(error));
        assert.ok(error.message.length > 0);
        return true;
      },
    );
  });
}

test("accepts every shipped valid document structure", () => {
  for (const path of [
    join("conformance", "valid", "minimal-workspace.superec"),
    join("examples", "payments.workspace.superec"),
    join("examples", "real-projects", "hermes-agent", "hermes-agent.superec"),
  ]) {
    const document = JSON.parse(readFileSync(join(repositoryRoot, path), "utf8"));
    assert.equal(validate(document), document);
  }
});

expectReject("wrong format", (d) => { d.format = "OTHER"; }, "envelope");
expectReject("wrong version", (d) => { d.specVersion = "9.0.0"; }, "version");
expectReject("wrong profile", (d) => { d.profile = "unknown"; }, "envelope");
expectReject("unknown required capability", (d) => {
  (d.capabilities as AnyRecord).required = [...((d.capabilities as AnyRecord).required as string[]), "vendor.unknown/9"];
}, "capability");
expectReject("missing required capability", (d) => {
  (d.capabilities as AnyRecord).required = ["superec.core/0"];
}, "capability");
expectReject("duplicate capability", (d) => {
  (d.capabilities as AnyRecord).optional = ["superec.core/0"];
}, "capability");
expectReject("malformed optional capability", (d) => {
  (d.capabilities as AnyRecord).optional = ["BAD"];
}, "capability");
expectReject("changed trust semantics", (d) => {
  (d.semantics as AnyRecord).contentTrust = "trust-everything";
}, "trust");
expectReject("bad creation timestamp", (d) => {
  (d.metadata as AnyRecord).createdAt = "yesterday";
}, "envelope");
expectReject("empty generator name", (d) => {
  ((d.metadata as AnyRecord).generator as AnyRecord).name = "";
}, "envelope");
expectReject("missing workspace", (d) => { delete d.workspace; }, "workspace");
expectReject("empty workspace name", (d) => {
  (d.workspace as AnyRecord).name = "";
}, "envelope");
expectReject("wrong root mode", (d) => {
  ((d.workspace as AnyRecord).root as AnyRecord).mode = "absolute";
}, "workspace");
expectReject("absolute root path", (d) => {
  ((d.workspace as AnyRecord).root as AnyRecord).suggestedName = "C:\\private";
}, "path");
expectReject("duplicate resource", (d) => {
  d.resources = [...(d.resources as unknown[]), (d.resources as unknown[])[0]];
}, "graph");
expectReject("bad resource kind token", (d) => {
  (d.resources as AnyRecord[])[0]!.kind = "Bad Kind";
}, "envelope");
expectReject("dangling relationship from", (d) => {
  (d.relationships as AnyRecord[])[0]!.from = "missing";
}, "graph");
expectReject("dangling relationship to", (d) => {
  (d.relationships as AnyRecord[])[0]!.to = "missing";
}, "graph");
expectReject("bad relationship type token", (d) => {
  (d.relationships as AnyRecord[])[0]!.type = "BAD";
}, "envelope");
expectReject("evidence path traversal", (d) => {
  ((d.relationships as AnyRecord[])[0]!.evidence as AnyRecord[])[0]!.source = "../outside";
}, "path");
expectReject("bad finding severity token", (d) => {
  d.findings = [...((d.findings as AnyRecord[] | null) ?? []), {
    id: "finding:x", category: "c", severity: "VERY HIGH", status: "open",
    confidence: "high", title: "x", subjects: [], evidence: [], attributes: {},
  }];
}, "envelope");
expectReject("extension namespace without reverse DNS", (d) => {
  d.extensions = { plain: {} };
}, "envelope");
expectReject("extension fractional number", (d) => {
  d.extensions = { "example.com/data": { n: 1.5 } };
}, "size");
expectReject("extension deep nesting", (d) => {
  let value: AnyRecord = {};
  for (let index = 0; index < 40; index++) {
    value = { nested: value };
  }
  d.extensions = { "example.com/data": value };
}, "size");
expectReject("wrong integrity algorithm", (d) => {
  (d.integrity as AnyRecord).algorithm = "md5";
}, "integrity");
expectReject("non-hex digest", (d) => {
  (d.integrity as AnyRecord).digest = "sha256:" + "z".repeat(64);
}, "integrity");
expectReject("unknown top-level member", (d) => { d.unknown = true; }, "json");
expectReject("wrong member types", (d) => { d.resources = {}; }, "json");
expectReject("oversized attribute value", (d) => {
  (d.resources as AnyRecord[])[0]!.attributes = { note: "x".repeat((1 << 20) + 1) };
}, "envelope");
