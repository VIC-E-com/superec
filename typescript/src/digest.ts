import { createHash } from "node:crypto";
import { canonicalize } from "./canonicalize.js";
import { validationError } from "./errors.js";
import type { SuperecDocument } from "./document.js";

/**
 * Computes the SUPEREC integrity digest: SHA-256 over the RFC 8785 canonical
 * form of the document with its integrity values zeroed (the
 * "document-without-integrity" scope). Matches the Go SDK byte for byte, so
 * digests verify across implementations.
 */
export function digest(document: SuperecDocument): string {
  if (document === null || typeof document !== "object") {
    throw validationError("envelope", "", "document is required");
  }
  const scoped = {
    ...document,
    integrity: { algorithm: "", canonicalization: "", scope: "", digest: "" },
  };
  const canonical = canonicalize(scoped);
  return "sha256:" + createHash("sha256").update(canonical, "utf8").digest("hex");
}
