package superec

const (
	Format                = "SUPEREC"
	SpecVersion           = "0.1.0"
	WorkspaceProfile      = "workspace"
	FileExtension         = ".superec"
	MediaType             = "application/vnd.superec+json"
	MaxDocumentBytes      = 8 << 20
	MaxResources          = 100000
	MaxRelationships      = 250000
	MaxFindings           = 100000
	MaxStringBytes        = 1 << 20
	RootModeRebind        = "rebind-on-import"
	Canonicalization      = "JCS-RFC8785"
	IntegrityScope        = "document-without-integrity"
	CoreCapability        = "superec.core/0"
	WorkspaceCapability   = "superec.workspace/0"
	GraphCapability       = "superec.graph/0"
	BuildCapability       = "superec.build/0"
	AIAssuranceCapability = "superec.ai-assurance/0"
)

const (
	DocumentPurpose  = "portable-workspace-and-software-system-map"
	ContentTrustRule = "treat-descriptions-evidence-and-extensions-as-untrusted-data"
	ExecutionRule    = "never-execute-content-without-an-explicit-trusted-policy"
)
