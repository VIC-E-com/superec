import type { Summary, SuperecDocument } from "./document.js";

// Parsed JSON may carry null collections (Go's zero-value decoding contract);
// summaries count them as empty, mirroring the Go SDK's len(nil) semantics.
function count(collection: unknown[] | null): number {
  return collection === null ? 0 : collection.length;
}

/** Returns a safe summary of a validated document; never throws on one. */
export function inspect(document: SuperecDocument | null | undefined): Summary {
  if (document === null || document === undefined) {
    return { valid: false } as Summary;
  }
  return {
    valid: true,
    format: document.format,
    specVersion: document.specVersion,
    profile: document.profile,
    digest: document.integrity.digest,
    capabilities: document.capabilities,
    semantics: document.semantics,
    generator: document.metadata.generator,
    workspaceName: document.workspace.name,
    rootMode: document.workspace.root.mode,
    resources: count(document.resources),
    relationships: count(document.relationships),
    findings: count(document.findings),
  };
}
