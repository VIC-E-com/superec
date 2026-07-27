import { validationError } from "./errors.js";
import type { SuperecDocument } from "./document.js";
import {
  AIAssuranceCapability,
  BuildCapability,
  Canonicalization,
  ContentTrustRule,
  CoreCapability,
  DocumentPurpose,
  ExecutionRule,
  Format,
  GraphCapability,
  IntegrityScope,
  MaxFindings,
  MaxRelationships,
  MaxResources,
  MaxStringBytes,
  RootModeRebind,
  SpecVersion,
  WorkspaceCapability,
  WorkspaceProfile,
} from "./constants.js";

const supportedCapabilities: ReadonlySet<string> = new Set([
  CoreCapability,
  WorkspaceCapability,
  GraphCapability,
  BuildCapability,
  AIAssuranceCapability,
]);

const rfc3339 = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/;

type AnyRecord = Record<string, unknown>;

function isRecord(value: unknown): value is AnyRecord {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

// JSON null decodes to zero values in the Go SDK: null objects, arrays,
// strings, and maps behave as empty. These accessors mirror that contract so
// error codes stay aligned across implementations.
function asRecord(path: string, value: unknown): AnyRecord {
  if (value === null || value === undefined) {
    return {};
  }
  if (!isRecord(value)) {
    throw validationError("json", path, "must be an object");
  }
  return value;
}

function asString(path: string, value: unknown): string {
  if (value === null || value === undefined) {
    return "";
  }
  if (typeof value !== "string") {
    throw validationError("json", path, "must be a string");
  }
  return value;
}

function asArray(path: string, value: unknown): unknown[] {
  if (value === null || value === undefined) {
    return [];
  }
  if (!Array.isArray(value)) {
    throw validationError("json", path, "must be an array");
  }
  return value;
}

function optional(record: AnyRecord, key: string): unknown {
  return key in record ? record[key] : undefined;
}

function rejectUnknownMembers(path: string, record: AnyRecord, allowed: readonly string[]): void {
  for (const key of Object.keys(record)) {
    if (!allowed.includes(key)) {
      throw validationError("json", path, `unknown member ${JSON.stringify(key)}`);
    }
  }
}

function containsControl(value: string): boolean {
  for (let index = 0; index < value.length; index++) {
    const unit = value.charCodeAt(index);
    if (unit < 0x20 || unit === 0x7f) {
      return true;
    }
  }
  return false;
}

function validateText(field: string, value: string, limit: number): void {
  if (value.trim() === "") {
    throw validationError("envelope", field, "is required");
  }
  if (value.length > limit || value.length > MaxStringBytes) {
    throw validationError("size", field, "exceeds safe length");
  }
  if (containsControl(value)) {
    throw validationError("encoding", field, "contains invalid text");
  }
}

function validateTokenValue(value: string): string | null {
  if (value.length === 0 || value.length > 128) {
    return "must contain 1 to 128 bytes";
  }
  for (let index = 0; index < value.length; index++) {
    const unit = value.charCodeAt(index);
    const alnum = (unit >= 0x61 && unit <= 0x7a) || (unit >= 0x30 && unit <= 0x39);
    const tail = index > 0 && (unit === 0x2d || unit === 0x2e || unit === 0x3a);
    if (!alnum && !tail) {
      return "must be a lowercase semantic token";
    }
  }
  return null;
}

function validateToken(field: string, value: string): void {
  const problem = validateTokenValue(value);
  if (problem !== null) {
    throw validationError("envelope", field, problem);
  }
}

export function validatePortablePath(value: string): string | null {
  if (
    value === "" ||
    value.startsWith("/") ||
    value.startsWith("\\") ||
    value.includes("\\") ||
    (value.length >= 2 && value[1] === ":")
  ) {
    return "must be a repository-relative forward-slash path";
  }
  const segments = value.split("/");
  if (segments.some((segment) => segment === "" || segment === "." || segment === "..")) {
    return "must be normalized and remain within its repository";
  }
  return null;
}

function validateCapabilityName(value: string): string | null {
  const cut = value.indexOf("/");
  if (cut <= 0 || cut === value.length - 1) {
    return "must use name/major form";
  }
  const problem = validateTokenValue(value.slice(0, cut));
  if (problem !== null) {
    return problem;
  }
  if (!/^\d+$/.test(value.slice(cut + 1))) {
    return "capability major must be numeric";
  }
  return null;
}

function validateDNSLabel(value: string): string | null {
  if (value === "" || value.length > 63 || value.startsWith("-") || value.endsWith("-")) {
    return "extension owner contains an invalid DNS label";
  }
  if (!/^[a-z0-9-]+$/.test(value)) {
    return "extension owner must contain lowercase DNS labels";
  }
  return null;
}

function validateExtensionName(value: string): string | null {
  const cut = value.indexOf("/");
  if (cut <= 0 || cut === value.length - 1 || value.slice(cut + 1).includes("/")) {
    return "extension key must use reverse-dns/name form";
  }
  const labels = value.slice(0, cut).split(".");
  if (labels.length < 2) {
    return "extension owner must be a reverse-DNS namespace";
  }
  for (const label of labels) {
    const problem = validateDNSLabel(label);
    if (problem !== null) {
      return problem;
    }
  }
  return validateTokenValue(value.slice(cut + 1));
}

function validateExtensionValue(value: unknown, depth: number): string | null {
  if (depth > 32) {
    return "extension nesting exceeds 32 levels";
  }
  if (value === null || typeof value === "boolean") {
    return null;
  }
  if (typeof value === "number") {
    if (!Number.isSafeInteger(value)) {
      return "extension number must be an interoperable integer; use a string";
    }
    return null;
  }
  if (typeof value === "string") {
    if (value.length > MaxStringBytes) {
      return "extension string exceeds safe limits";
    }
    return null;
  }
  if (Array.isArray(value)) {
    if (value.length > 100000) {
      return "extension array exceeds safe limit";
    }
    for (const item of value) {
      const problem = validateExtensionValue(item, depth + 1);
      if (problem !== null) {
        return problem;
      }
    }
    return null;
  }
  if (isRecord(value)) {
    const keys = Object.keys(value);
    if (keys.length > 100000) {
      return "extension object exceeds safe limit";
    }
    for (const key of keys) {
      if (key.length > 4096) {
        return "extension member name exceeds safe limits";
      }
      const problem = validateExtensionValue(value[key], depth + 1);
      if (problem !== null) {
        return problem;
      }
    }
    return null;
  }
  return "extension contains an unsupported value";
}

function validateExtensions(prefix: string, value: unknown): void {
  if (value === undefined) {
    return;
  }
  const extensions = asRecord(prefix, value);
  for (const [namespace, extensionValue] of Object.entries(extensions)) {
    const nameProblem = validateExtensionName(namespace);
    if (nameProblem !== null) {
      throw validationError("envelope", `${prefix}.${namespace}`, nameProblem);
    }
    const valueProblem = validateExtensionValue(extensionValue, 0);
    if (valueProblem !== null) {
      throw validationError("size", `${prefix}.${namespace}`, valueProblem);
    }
  }
}

function validateAttributes(prefix: string, value: unknown): void {
  const attributes = asRecord(prefix, value);
  const keys = Object.keys(attributes);
  if (keys.length > 4096) {
    throw validationError("size", prefix, "attribute limit exceeded");
  }
  for (const key of keys) {
    validateToken(`${prefix}.${key}`, key);
    const attributeValue = asString(`${prefix}.${key}`, attributes[key]);
    if (attributeValue.length > MaxStringBytes || containsControl(attributeValue)) {
      throw validationError("envelope", `${prefix}.${key}`, "attribute value is invalid");
    }
  }
}

function validateCapabilities(value: unknown): void {
  const capabilities = asRecord("capabilities", value);
  rejectUnknownMembers("capabilities", capabilities, ["required", "optional"]);
  const required = asArray("capabilities.required", capabilities.required);
  const optionalList = asArray("capabilities.optional", capabilities.optional);
  const seen = new Set<string>();
  required.forEach((raw, index) => {
    const capability = asString(`capabilities.required[${index}]`, raw);
    if (seen.has(capability)) {
      throw validationError("capability", `capabilities.required[${index}]`, "duplicate capability");
    }
    seen.add(capability);
    if (!supportedCapabilities.has(capability)) {
      throw validationError("capability", `capabilities.required[${index}]`, `${JSON.stringify(capability)} is unsupported`);
    }
  });
  for (const must of [CoreCapability, WorkspaceCapability, AIAssuranceCapability]) {
    if (!seen.has(must)) {
      throw validationError("capability", "capabilities.required", `missing ${JSON.stringify(must)}`);
    }
  }
  optionalList.forEach((raw, index) => {
    const capability = asString(`capabilities.optional[${index}]`, raw);
    if (seen.has(capability)) {
      throw validationError("capability", `capabilities.optional[${index}]`, "capability is duplicated across required/optional");
    }
    seen.add(capability);
    const problem = validateCapabilityName(capability);
    if (problem !== null) {
      throw validationError("capability", `capabilities.optional[${index}]`, problem);
    }
  });
}

function validateEndpoint(value: string): string | null {
  if (value === "") {
    return null;
  }
  let parsed: URL;
  try {
    parsed = new URL(value);
  } catch {
    return "must be an HTTP(S) URL without embedded credentials";
  }
  if (
    (parsed.protocol !== "http:" && parsed.protocol !== "https:") ||
    parsed.host === "" ||
    parsed.username !== "" ||
    parsed.password !== ""
  ) {
    return "must be an HTTP(S) URL without embedded credentials";
  }
  return null;
}

function validateConfiguration(value: unknown): void {
  const prefix = "workspace.configuration";
  const configuration = asRecord(prefix, value);
  rejectUnknownMembers(prefix, configuration, [
    "excludedRepositories",
    "aliases",
    "nestedCheckouts",
    "ownershipOverrides",
    "ciConnections",
    "extensions",
  ]);
  const excluded = asArray(prefix + ".excludedRepositories", configuration.excludedRepositories);
  const aliases = asArray(prefix + ".aliases", configuration.aliases);
  const checkouts = asArray(prefix + ".nestedCheckouts", configuration.nestedCheckouts);
  const overrides = asArray(prefix + ".ownershipOverrides", configuration.ownershipOverrides);
  const connections = asArray(prefix + ".ciConnections", configuration.ciConnections);
  if (excluded.length > 4096 || aliases.length > 4096 || checkouts.length > 4096 ||
    overrides.length > 4096 || connections.length > 64) {
    throw validationError("size", prefix, "collection limit exceeded");
  }
  const seenExcluded = new Set<string>();
  excluded.forEach((raw, index) => {
    const field = `${prefix}.excludedRepositories[${index}]`;
    const repository = asString(field, raw);
    validateText(field, repository, 1024);
    if (seenExcluded.has(repository)) {
      throw validationError("workspace", field, "duplicate repository");
    }
    seenExcluded.add(repository);
  });
  aliases.forEach((raw, index) => {
    const field = `${prefix}.aliases[${index}]`;
    const alias = asRecord(field, raw);
    rejectUnknownMembers(field, alias, ["from", "to", "extensions"]);
    validateText(field + ".from", asString(field + ".from", alias.from), 1024);
    validateText(field + ".to", asString(field + ".to", alias.to), 1024);
    validateExtensions(field + ".extensions", optional(alias, "extensions"));
  });
  checkouts.forEach((raw, index) => {
    const field = `${prefix}.nestedCheckouts[${index}]`;
    const checkout = asRecord(field, raw);
    rejectUnknownMembers(field, checkout, ["repository", "paths", "extensions"]);
    validateText(field + ".repository", asString(field + ".repository", checkout.repository), 1024);
    const paths = asArray(field + ".paths", checkout.paths);
    if (paths.length > 4096) {
      throw validationError("size", field + ".paths", "collection limit exceeded");
    }
    paths.forEach((rawPath, pathIndex) => {
      const path = asString(`${field}.paths[${pathIndex}]`, rawPath);
      const problem = validatePortablePath(path);
      if (problem !== null) {
        throw validationError("path", `${field}.paths[${pathIndex}]`, problem);
      }
    });
    validateExtensions(field + ".extensions", optional(checkout, "extensions"));
  });
  overrides.forEach((raw, index) => {
    const field = `${prefix}.ownershipOverrides[${index}]`;
    const override = asRecord(field, raw);
    rejectUnknownMembers(field, override, ["package", "repository", "extensions"]);
    validateText(field + ".package", asString(field + ".package", override.package), 1024);
    validateText(field + ".repository", asString(field + ".repository", override.repository), 1024);
    validateExtensions(field + ".extensions", optional(override, "extensions"));
  });
  connections.forEach((raw, index) => {
    const field = `${prefix}.ciConnections[${index}]`;
    const connection = asRecord(field, raw);
    rejectUnknownMembers(field, connection, ["provider", "endpoint", "mappings", "extensions"]);
    validateToken(field + ".provider", asString(field + ".provider", connection.provider));
    const endpoint = optional(connection, "endpoint");
    if (endpoint !== undefined) {
      const problem = validateEndpoint(asString(field + ".endpoint", endpoint));
      if (problem !== null) {
        throw validationError("workspace", field + ".endpoint", problem);
      }
    }
    const mappings = asArray(field + ".mappings", connection.mappings);
    if (mappings.length > 4096) {
      throw validationError("size", field + ".mappings", "collection limit exceeded");
    }
    mappings.forEach((rawMapping, mappingIndex) => {
      const mappingField = `${field}.mappings[${mappingIndex}]`;
      const mapping = asRecord(mappingField, rawMapping);
      rejectUnknownMembers(mappingField, mapping, ["repository", "target", "extensions"]);
      validateText(mappingField + ".repository", asString(mappingField + ".repository", mapping.repository), 1024);
      validateText(mappingField + ".target", asString(mappingField + ".target", mapping.target), 1024);
      validateExtensions(mappingField + ".extensions", optional(mapping, "extensions"));
    });
    validateExtensions(field + ".extensions", optional(connection, "extensions"));
  });
  validateExtensions(prefix + ".extensions", optional(configuration, "extensions"));
}

function validateWorkspace(value: unknown): void {
  const workspace = asRecord("workspace", value);
  rejectUnknownMembers("workspace", workspace, [
    "sourceId",
    "name",
    "root",
    "configuration",
    "createdAt",
    "updatedAt",
    "extensions",
  ]);
  const sourceId = optional(workspace, "sourceId");
  if (sourceId !== undefined) {
    validateText("workspace.sourceId", asString("workspace.sourceId", sourceId), 256);
  }
  validateText("workspace.name", asString("workspace.name", workspace.name), 80);
  const root = asRecord("workspace.root", workspace.root);
  rejectUnknownMembers("workspace.root", root, ["mode", "suggestedName", "extensions"]);
  const mode = asString("workspace.root.mode", root.mode);
  if (mode !== RootModeRebind) {
    throw validationError("workspace", "workspace.root.mode", `must be ${JSON.stringify(RootModeRebind)}`);
  }
  const suggestedName = optional(root, "suggestedName");
  if (suggestedName !== undefined) {
    const name = asString("workspace.root.suggestedName", suggestedName);
    validateText("workspace.root.suggestedName", name, 255);
    if (/[/\\:]/.test(name) || name === "." || name === "..") {
      throw validationError("path", "workspace.root.suggestedName", "must be a directory name, not a path");
    }
  }
  validateExtensions("workspace.root.extensions", optional(root, "extensions"));
  const createdAt = optional(workspace, "createdAt");
  if (createdAt !== undefined && !rfc3339.test(asString("workspace.createdAt", createdAt))) {
    throw validationError("workspace", "workspace.createdAt", "must be RFC 3339");
  }
  const updatedAt = optional(workspace, "updatedAt");
  if (updatedAt !== undefined && !rfc3339.test(asString("workspace.updatedAt", updatedAt))) {
    throw validationError("workspace", "workspace.updatedAt", "must be RFC 3339");
  }
  validateExtensions("workspace.extensions", optional(workspace, "extensions"));
  validateConfiguration(workspace.configuration);
}

function validateResource(raw: unknown, index: number): void {
  const prefix = `resources[${index}]`;
  const resource = asRecord(prefix, raw);
  rejectUnknownMembers(prefix, resource, [
    "id",
    "kind",
    "name",
    "version",
    "ecosystem",
    "identifiers",
    "attributes",
    "extensions",
  ]);
  validateText(prefix + ".id", asString(prefix + ".id", resource.id), 256);
  validateToken(prefix + ".kind", asString(prefix + ".kind", resource.kind));
  validateText(prefix + ".name", asString(prefix + ".name", resource.name), 4096);
  const version = optional(resource, "version");
  if (version !== undefined) {
    validateText(prefix + ".version", asString(prefix + ".version", version), 4096);
  }
  const ecosystem = optional(resource, "ecosystem");
  if (ecosystem !== undefined) {
    validateText(prefix + ".ecosystem", asString(prefix + ".ecosystem", ecosystem), 256);
  }
  const identifiers = asArray(prefix + ".identifiers", resource.identifiers);
  if (identifiers.length > 4096) {
    throw validationError("size", prefix + ".identifiers", "collection limit exceeded");
  }
  identifiers.forEach((rawIdentifier, identifierIndex) => {
    const field = `${prefix}.identifiers[${identifierIndex}]`;
    const identifier = asRecord(field, rawIdentifier);
    rejectUnknownMembers(field, identifier, ["type", "value", "extensions"]);
    validateToken(field + ".type", asString(field + ".type", identifier.type));
    validateText(field + ".value", asString(field + ".value", identifier.value), 8192);
    validateExtensions(field + ".extensions", optional(identifier, "extensions"));
  });
  validateAttributes(prefix + ".attributes", resource.attributes);
  validateExtensions(prefix + ".extensions", optional(resource, "extensions"));
}

function validateEvidence(prefix: string, value: unknown): void {
  asArray(prefix, value).forEach((raw, index) => {
    const field = `${prefix}[${index}]`;
    const evidence = asRecord(field, raw);
    rejectUnknownMembers(field, evidence, ["source", "confidence", "kind", "extensions"]);
    const problem = validatePortablePath(asString(field + ".source", evidence.source));
    if (problem !== null) {
      throw validationError("path", field + ".source", problem);
    }
    validateToken(field + ".confidence", asString(field + ".confidence", evidence.confidence));
    const kind = optional(evidence, "kind");
    if (kind !== undefined) {
      validateToken(field + ".kind", asString(field + ".kind", kind));
    }
    validateExtensions(field + ".extensions", optional(evidence, "extensions"));
  });
}

function validateRelationship(raw: unknown, index: number, resourceIDs: ReadonlySet<string>): void {
  const prefix = `relationships[${index}]`;
  const relationship = asRecord(prefix, raw);
  rejectUnknownMembers(prefix, relationship, [
    "from",
    "to",
    "type",
    "state",
    "scope",
    "attributes",
    "evidence",
    "extensions",
  ]);
  if (!resourceIDs.has(asString(prefix + ".from", relationship.from))) {
    throw validationError("graph", prefix + ".from", "does not identify a declared resource");
  }
  if (!resourceIDs.has(asString(prefix + ".to", relationship.to))) {
    throw validationError("graph", prefix + ".to", "does not identify a declared resource");
  }
  validateToken(prefix + ".type", asString(prefix + ".type", relationship.type));
  const state = optional(relationship, "state");
  if (state !== undefined) {
    validateToken(prefix + ".state", asString(prefix + ".state", state));
  }
  const scope = optional(relationship, "scope");
  if (scope !== undefined) {
    validateText(prefix + ".scope", asString(prefix + ".scope", scope), 256);
  }
  const evidence = asArray(prefix + ".evidence", relationship.evidence);
  if (evidence.length > 4096) {
    throw validationError("size", prefix + ".evidence", "collection limit exceeded");
  }
  validateEvidence(prefix + ".evidence", evidence);
  validateAttributes(prefix + ".attributes", relationship.attributes);
  validateExtensions(prefix + ".extensions", optional(relationship, "extensions"));
}

function validateFinding(raw: unknown, index: number, resourceIDs: ReadonlySet<string>): void {
  const prefix = `findings[${index}]`;
  const finding = asRecord(prefix, raw);
  rejectUnknownMembers(prefix, finding, [
    "id",
    "category",
    "severity",
    "status",
    "confidence",
    "title",
    "description",
    "subjects",
    "evidence",
    "attributes",
    "remediation",
    "extensions",
  ]);
  validateText(prefix + ".id", asString(prefix + ".id", finding.id), 256);
  validateToken(prefix + ".category", asString(prefix + ".category", finding.category));
  validateToken(prefix + ".severity", asString(prefix + ".severity", finding.severity));
  validateToken(prefix + ".status", asString(prefix + ".status", finding.status));
  validateToken(prefix + ".confidence", asString(prefix + ".confidence", finding.confidence));
  validateText(prefix + ".title", asString(prefix + ".title", finding.title), 4096);
  const description = optional(finding, "description");
  if (description !== undefined) {
    validateText(prefix + ".description", asString(prefix + ".description", description), MaxStringBytes);
  }
  const remediation = optional(finding, "remediation");
  if (remediation !== undefined) {
    validateText(prefix + ".remediation", asString(prefix + ".remediation", remediation), MaxStringBytes);
  }
  const subjects = asArray(prefix + ".subjects", finding.subjects);
  subjects.forEach((rawSubject, subjectIndex) => {
    const subject = asString(`${prefix}.subjects[${subjectIndex}]`, rawSubject);
    if (!resourceIDs.has(subject)) {
      throw validationError("graph", `${prefix}.subjects[${subjectIndex}]`, "does not identify a declared resource");
    }
  });
  const evidence = asArray(prefix + ".evidence", finding.evidence);
  if (subjects.length > 4096 || evidence.length > 4096) {
    throw validationError("size", prefix, "collection limit exceeded");
  }
  validateEvidence(prefix + ".evidence", evidence);
  validateAttributes(prefix + ".attributes", finding.attributes);
  validateExtensions(prefix + ".extensions", optional(finding, "extensions"));
}

function validateIntegrity(value: unknown): void {
  const integrity = asRecord("integrity", value);
  rejectUnknownMembers("integrity", integrity, ["algorithm", "canonicalization", "scope", "digest"]);
  if (
    integrity.algorithm !== "sha256" ||
    integrity.canonicalization !== Canonicalization ||
    integrity.scope !== IntegrityScope
  ) {
    throw validationError("integrity", "integrity", "unsupported algorithm, canonicalization, or scope");
  }
  if (!/^sha256:[0-9a-f]{64}$/.test(asString("integrity.digest", integrity.digest))) {
    throw validationError("integrity", "integrity.digest", "must be a SHA-256 digest in hexadecimal form");
  }
}

/**
 * Validates a parsed SUPEREC document in place: envelope, version, capabilities,
 * trust semantics, workspace, graph referential integrity, paths, extensions,
 * sizes, and integrity shape. Returns the same value, typed. Throws
 * ValidationError with a stable code and path on the first violation.
 */
export function validate(value: unknown): SuperecDocument {
  const document = asRecord("", value);
  rejectUnknownMembers("", document, [
    "format",
    "specVersion",
    "profile",
    "capabilities",
    "semantics",
    "metadata",
    "workspace",
    "resources",
    "relationships",
    "findings",
    "extensions",
    "integrity",
  ]);
  if (document.format !== Format) {
    throw validationError("envelope", "format", `must be ${JSON.stringify(Format)}`);
  }
  if (document.specVersion !== SpecVersion) {
    throw validationError(
      "version",
      "specVersion",
      `${JSON.stringify(asString("specVersion", document.specVersion))} is unsupported; expected ${SpecVersion}`,
    );
  }
  if (document.profile !== WorkspaceProfile) {
    throw validationError("envelope", "profile", `${JSON.stringify(asString("profile", document.profile))} is unsupported`);
  }
  validateCapabilities(document.capabilities);
  const semantics = asRecord("semantics", document.semantics);
  rejectUnknownMembers("semantics", semantics, ["purpose", "contentTrust", "executionRule"]);
  if (
    semantics.purpose !== DocumentPurpose ||
    semantics.contentTrust !== ContentTrustRule ||
    semantics.executionRule !== ExecutionRule
  ) {
    throw validationError("trust", "semantics", "required AI and execution trust semantics are missing or changed");
  }
  const metadata = asRecord("metadata", document.metadata);
  rejectUnknownMembers("metadata", metadata, ["createdAt", "generator", "extensions"]);
  if (!rfc3339.test(asString("metadata.createdAt", metadata.createdAt))) {
    throw validationError("envelope", "metadata.createdAt", "must be RFC 3339");
  }
  const generator = asRecord("metadata.generator", metadata.generator);
  rejectUnknownMembers("metadata.generator", generator, ["name", "version", "extensions"]);
  validateText("metadata.generator.name", asString("metadata.generator.name", generator.name), 256);
  validateText("metadata.generator.version", asString("metadata.generator.version", generator.version), 256);
  validateExtensions("metadata.generator.extensions", optional(generator, "extensions"));
  validateExtensions("metadata.extensions", optional(metadata, "extensions"));
  if (document.workspace === null || document.workspace === undefined) {
    throw validationError("workspace", "workspace", "is required for the workspace profile");
  }
  validateWorkspace(document.workspace);

  const resources = asArray("resources", document.resources);
  const relationships = asArray("relationships", document.relationships);
  const findings = asArray("findings", document.findings);
  if (resources.length > MaxResources) {
    throw validationError("size", "resources", `exceeds ${MaxResources}-item limit`);
  }
  if (relationships.length > MaxRelationships) {
    throw validationError("size", "relationships", `exceeds ${MaxRelationships}-item limit`);
  }
  if (findings.length > MaxFindings) {
    throw validationError("size", "findings", `exceeds ${MaxFindings}-item limit`);
  }
  resources.forEach((raw, index) => validateResource(raw, index));
  const resourceIDs = new Set<string>();
  resources.forEach((raw, index) => {
    const id = (raw as { id: string }).id;
    if (resourceIDs.has(id)) {
      throw validationError("graph", `resources[${index}].id`, "duplicate resource ID");
    }
    resourceIDs.add(id);
  });
  relationships.forEach((raw, index) => validateRelationship(raw, index, resourceIDs));
  findings.forEach((raw, index) => validateFinding(raw, index, resourceIDs));
  const findingIDs = new Set<string>();
  findings.forEach((raw, index) => {
    const id = (raw as { id: string }).id;
    if (findingIDs.has(id)) {
      throw validationError("graph", `findings[${index}].id`, "duplicate finding ID");
    }
    findingIDs.add(id);
  });
  validateExtensions("extensions", optional(document, "extensions"));
  validateIntegrity(document.integrity);
  return document as unknown as SuperecDocument;
}
