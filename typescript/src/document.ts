/** SUPEREC 0.1.0 document model. Field names match the JSON schema exactly. */

export type Extensions = Record<string, unknown>;

export interface Capabilities {
  required: string[];
  optional: string[];
}

export interface Semantics {
  purpose: string;
  contentTrust: string;
  executionRule: string;
}

export interface Generator {
  name: string;
  version: string;
  extensions?: Extensions;
}

export interface Metadata {
  createdAt: string;
  generator: Generator;
  extensions?: Extensions;
}

export interface WorkspaceRoot {
  mode: string;
  suggestedName?: string;
  extensions?: Extensions;
}

export interface Alias {
  from: string;
  to: string;
  extensions?: Extensions;
}

export interface NestedCheckout {
  repository: string;
  paths: string[];
  extensions?: Extensions;
}

export interface OwnershipOverride {
  package: string;
  repository: string;
  extensions?: Extensions;
}

export interface CIMapping {
  repository: string;
  target: string;
  extensions?: Extensions;
}

export interface CIConnection {
  provider: string;
  endpoint?: string;
  mappings: CIMapping[];
  extensions?: Extensions;
}

export interface Configuration {
  excludedRepositories: string[];
  aliases: Alias[];
  nestedCheckouts: NestedCheckout[];
  ownershipOverrides: OwnershipOverride[];
  ciConnections: CIConnection[];
  extensions?: Extensions;
}

export interface Workspace {
  sourceId?: string;
  name: string;
  root: WorkspaceRoot;
  configuration: Configuration;
  createdAt?: string;
  updatedAt?: string;
  extensions?: Extensions;
}

export interface Identifier {
  type: string;
  value: string;
  extensions?: Extensions;
}

export interface Resource {
  id: string;
  kind: string;
  name: string;
  version?: string;
  ecosystem?: string;
  identifiers: Identifier[];
  attributes: Record<string, string>;
  extensions?: Extensions;
}

export interface Evidence {
  source: string;
  confidence: string;
  kind?: string;
  extensions?: Extensions;
}

export interface Relationship {
  from: string;
  to: string;
  type: string;
  state?: string;
  scope?: string;
  attributes: Record<string, string>;
  evidence: Evidence[];
  extensions?: Extensions;
}

export interface Finding {
  id: string;
  category: string;
  severity: string;
  status: string;
  confidence: string;
  title: string;
  description?: string;
  subjects: string[];
  evidence: Evidence[];
  attributes: Record<string, string>;
  remediation?: string;
  extensions?: Extensions;
}

export interface Integrity {
  algorithm: string;
  canonicalization: string;
  scope: string;
  digest: string;
}

export interface SuperecDocument {
  format: string;
  specVersion: string;
  profile: string;
  capabilities: Capabilities;
  semantics: Semantics;
  metadata: Metadata;
  workspace: Workspace;
  resources: Resource[];
  relationships: Relationship[];
  findings: Finding[];
  extensions?: Extensions;
  integrity: Integrity;
}

export interface Summary {
  valid: boolean;
  format: string;
  specVersion: string;
  profile: string;
  digest: string;
  capabilities: Capabilities;
  semantics: Semantics;
  generator: Generator;
  workspaceName: string;
  rootMode: string;
  resources: number;
  relationships: number;
  findings: number;
}
