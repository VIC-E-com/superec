/** Stable diagnostic codes mirrored from the Go reference SDK. */
export type ErrorCode =
  | "envelope"
  | "version"
  | "capability"
  | "trust"
  | "workspace"
  | "graph"
  | "integrity"
  | "path"
  | "json"
  | "encoding"
  | "size";

/**
 * ValidationError carries a stable code, a JSON-ish path, and a message for
 * CLI, API, and AI consumers — the same contract as the Go SDK.
 */
export class ValidationError extends Error {
  readonly code: ErrorCode;
  readonly path: string;

  constructor(code: ErrorCode, path: string, message: string, options?: { cause?: unknown }) {
    super(`superec: ${code} violation at ${path || "$"}: ${message}`, options);
    this.name = "ValidationError";
    this.code = code;
    this.path = path;
  }
}

export function validationError(code: ErrorCode, path: string, message: string): ValidationError {
  return new ValidationError(code, path, message);
}
