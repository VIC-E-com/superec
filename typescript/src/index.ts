// SUPEREC system-map TypeScript SDK scaffold: constants, defensive parse,
// validation, RFC 8785 canonicalization, integrity digest, and inspect.

export {
  AIAssuranceCapability,
  BuildCapability,
  Canonicalization,
  ContentTrustRule,
  CoreCapability,
  DocumentPurpose,
  ExecutionRule,
  FileExtension,
  Format,
  GraphCapability,
  IntegrityScope,
  MaxDocumentBytes,
  MaxFindings,
  MaxRelationships,
  MaxResources,
  MaxStringBytes,
  MediaType,
  RootModeRebind,
  SpecVersion,
  WorkspaceCapability,
  WorkspaceProfile,
} from "./constants.js";

export { ValidationError, validationError } from "./errors.js";
export type { ErrorCode } from "./errors.js";
export { canonicalize, canonicalNumber, canonicalString } from "./canonicalize.js";
export { digest } from "./digest.js";
export { validate, validatePortablePath } from "./validate.js";
export { parse } from "./parse.js";
export { inspect } from "./inspect.js";
export type {
  Alias,
  Capabilities,
  CIConnection,
  CIMapping,
  Configuration,
  Evidence,
  Extensions,
  Finding,
  Generator,
  Identifier,
  Integrity,
  Metadata,
  NestedCheckout,
  OwnershipOverride,
  Relationship,
  Resource,
  Semantics,
  Summary,
  SuperecDocument,
  Workspace,
  WorkspaceRoot,
} from "./document.js";
