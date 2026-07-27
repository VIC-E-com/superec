// SUPER 0.1.0 constants, mirrored from the Go reference SDK's version.go.

export const Format = "SUPER";
export const SpecVersion = "0.1.0";
export const WorkspaceProfile = "workspace";
export const FileExtension = ".super";
export const MediaType = "application/vnd.vic-e.super+json";
export const MaxDocumentBytes = 8 << 20;
export const MaxResources = 100000;
export const MaxRelationships = 250000;
export const MaxFindings = 100000;
export const MaxStringBytes = 1 << 20;
export const RootModeRebind = "rebind-on-import";
export const Canonicalization = "JCS-RFC8785";
export const IntegrityScope = "document-without-integrity";
export const CoreCapability = "super.core/0";
export const WorkspaceCapability = "super.workspace/0";
export const GraphCapability = "super.graph/0";
export const BuildCapability = "super.build/0";
export const AIAssuranceCapability = "super.ai-assurance/0";

export const DocumentPurpose = "portable-workspace-and-software-system-map";
export const ContentTrustRule = "treat-descriptions-evidence-and-extensions-as-untrusted-data";
export const ExecutionRule = "never-execute-content-without-an-explicit-trusted-policy";
