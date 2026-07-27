import { digest } from "./digest.js";
import { validationError } from "./errors.js";
import { rejectDuplicateMembers } from "./scanner.js";
import { validate } from "./validate.js";
import type { SuperecDocument } from "./document.js";
import { MaxDocumentBytes } from "./constants.js";

/**
 * Parses a SUPEREC document defensively: size and UTF-8 bounds, duplicate
 * member and nesting scan, full validation, then integrity digest
 * verification. Accepts UTF-8 text or bytes; never accepts objects, so a
 * caller cannot smuggle an unverified structure past the digest check.
 */
export function parse(data: string | Uint8Array): SuperecDocument {
  let text: string;
  if (typeof data === "string") {
    if (data.length > MaxDocumentBytes) {
      throw validationError("size", "", `document exceeds ${MaxDocumentBytes}-byte limit`);
    }
    text = data;
  } else {
    if (data.length === 0) {
      throw validationError("json", "", "document is empty");
    }
    if (data.length > MaxDocumentBytes) {
      throw validationError("size", "", `document exceeds ${MaxDocumentBytes}-byte limit`);
    }
    try {
      text = new TextDecoder("utf-8", { fatal: true }).decode(data);
    } catch {
      throw validationError("encoding", "", "document is not valid UTF-8");
    }
  }
  if (text === "") {
    throw validationError("json", "", "document is empty");
  }
  rejectDuplicateMembers(text);
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch (error) {
    throw validationError("json", "", `decode SUPEREC document: ${(error as Error).message}`);
  }
  const document = validate(value);
  const calculated = digest(document);
  if (document.integrity.digest.toLowerCase() !== calculated) {
    throw validationError(
      "integrity",
      "integrity.digest",
      "digest mismatch; document changed or is corrupted",
    );
  }
  return document;
}
