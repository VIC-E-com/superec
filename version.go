package super

const (
	Format                = "SUPER"
	SpecVersion           = "0.1.0"
	WorkspaceProfile      = "workspace"
	FileExtension         = ".super"
	MediaType             = "application/vnd.vic-e.super+json"
	MaxDocumentBytes      = 8 << 20
	MaxResources          = 100000
	MaxRelationships      = 250000
	MaxFindings           = 100000
	MaxStringBytes        = 1 << 20
	RootModeRebind        = "rebind-on-import"
	Canonicalization      = "JCS-RFC8785"
	IntegrityScope        = "document-without-integrity"
	CoreCapability        = "super.core/0"
	WorkspaceCapability   = "super.workspace/0"
	GraphCapability       = "super.graph/0"
	BuildCapability       = "super.build/0"
	AIAssuranceCapability = "super.ai-assurance/0"
)

const (
	DocumentPurpose  = "portable-workspace-and-software-system-map"
	ContentTrustRule = "treat-descriptions-evidence-and-extensions-as-untrusted-data"
	ExecutionRule    = "never-execute-content-without-an-explicit-trusted-policy"
)
