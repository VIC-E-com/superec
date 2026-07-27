// SUPEREC 0.1.0 constants, mirrored from the Go reference SDK's version.go.

export const Format = "SUPEREC";
export const SpecVersion = "0.1.0";
export const WorkspaceProfile = "workspace";
export const FileExtension = ".superec";
export const MediaType = "application/vnd.superec+json";
export const MaxDocumentBytes = 8 << 20;
export const MaxResources = 100000;
export const MaxRelationships = 250000;
export const MaxFindings = 100000;
export const MaxStringBytes = 1 << 20;
export const RootModeRebind = "rebind-on-import";
export const Canonicalization = "JCS-RFC8785";
export const IntegrityScope = "document-without-integrity";
export const CoreCapability = "superec.core/0";
export const WorkspaceCapability = "superec.workspace/0";
export const GraphCapability = "superec.graph/0";
export const BuildCapability = "superec.build/0";
export const AIAssuranceCapability = "superec.ai-assurance/0";

export const DocumentPurpose = "portable-workspace-and-software-system-map";
export const ContentTrustRule = "treat-descriptions-evidence-and-extensions-as-untrusted-data";
export const ExecutionRule = "never-execute-content-without-an-explicit-trusted-policy";
