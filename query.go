package superec

import (
	"fmt"
	"sort"
)

// QueryKind identifies an agent-oriented graph primitive.
type QueryKind string

const (
	// QueryBlastRadius lists resources impacted when the origin changes or
	// fails: everything that transitively depends on it.
	QueryBlastRadius QueryKind = "blast-radius"
	// QueryGoverns lists resources governing the subject: owners and
	// constraining resources upstream, plus governed-by targets downstream.
	QueryGoverns QueryKind = "governs"
	// QueryOwners lists actor and repository endpoints of the subject's
	// owns/contains ownership chain.
	QueryOwners QueryKind = "owners"
	// QueryPath finds a shortest directed path between two resources.
	QueryPath QueryKind = "path"
	// QueryNode describes one resource with its incident edges and the
	// findings citing it.
	QueryNode QueryKind = "node"
)

// QueryReportFormat is the stable machine-report token for query results.
const QueryReportFormat = "superec-query-report/0"

// QueryOptions selects a graph primitive and its inputs. Zero-value options
// are invalid; Kind and the kind's subject arguments are required. States and
// MaxDepth apply to every traversal kind; EdgeTypes applies only to
// blast-radius and path.
type QueryOptions struct {
	Kind QueryKind
	// From is the origin resource ID for blast-radius and path.
	From string
	// To is the target resource ID for path.
	To string
	// ID is the subject resource ID for governs, owners, and node.
	ID string
	// EdgeTypes restricts traversed relationship types; nil traverses all.
	EdgeTypes []string
	// States restricts traversed relationship states; nil traverses all,
	// including edges without a state.
	States []string
	// MaxDepth bounds traversal hops; zero traverses without a depth bound.
	MaxDepth int
}

// QueryEdge is one traversed relationship in document direction with its
// evidence sources, satisfying the specification's citation mandate.
type QueryEdge struct {
	From       string   `json:"from"`
	To         string   `json:"to"`
	Type       string   `json:"type"`
	State      string   `json:"state"`
	Scope      string   `json:"scope,omitempty"`
	Confidence string   `json:"confidence,omitempty"`
	Evidence   []string `json:"evidence"`
}

// QueryResultEntry is one reached resource. Via cites the deterministic
// discovery edge; following Via edges back to the origin reconstructs the
// shortest-path chain. Via is null only for the path origin.
type QueryResultEntry struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	UntrustedName string     `json:"untrustedName"`
	Depth         int        `json:"depth"`
	Via           *QueryEdge `json:"via,omitempty"`
}

// QueryIncidentEdge is one edge touching a node-query subject.
type QueryIncidentEdge struct {
	Direction string `json:"direction"` // "outgoing" or "incoming"
	QueryEdge
}

// QueryNodeFinding references one finding citing a node-query subject.
type QueryNodeFinding struct {
	ID             string `json:"id"`
	Severity       string `json:"severity"`
	Status         string `json:"status"`
	Confidence     string `json:"confidence"`
	UntrustedTitle string `json:"untrustedTitle"`
}

// QueryNodeResult is the node-query answer: the subject, every incident edge
// in both directions, and every finding citing it.
type QueryNodeResult struct {
	ID            string              `json:"id"`
	Kind          string              `json:"kind"`
	UntrustedName string              `json:"untrustedName"`
	Version       string              `json:"version,omitempty"`
	Ecosystem     string              `json:"ecosystem,omitempty"`
	Edges         []QueryIncidentEdge `json:"edges"`
	Findings      []QueryNodeFinding  `json:"findings"`
}

// QueryEcho restates the effective query so reports are self-describing.
type QueryEcho struct {
	Kind      QueryKind `json:"kind"`
	From      string    `json:"from,omitempty"`
	To        string    `json:"to,omitempty"`
	ID        string    `json:"id,omitempty"`
	EdgeTypes []string  `json:"edgeTypes,omitempty"`
	States    []string  `json:"states,omitempty"`
	MaxDepth  int       `json:"maxDepth"`
}

// QueryReport is the stable machine-readable answer for every primitive.
// Document-provided names appear only in dedicated untrusted fields.
type QueryReport struct {
	ReportFormat string             `json:"reportFormat"`
	Query        QueryEcho          `json:"query"`
	SourceDigest string             `json:"sourceDigest"`
	ContentTrust string             `json:"contentTrust"`
	Results      []QueryResultEntry `json:"results"`
	PathComplete *bool              `json:"pathComplete,omitempty"`
	Node         *QueryNodeResult   `json:"node,omitempty"`
}

// Query validates document, executes one read-only graph primitive, and
// returns a deterministic, digest-pinned report. It performs no I/O, executes
// no document content, and never mutates the document.
func Query(document *Document, options QueryOptions) (*QueryReport, error) {
	if err := Validate(document); err != nil {
		return nil, err
	}
	if err := validateQueryOptions(options); err != nil {
		return nil, err
	}
	graph := newQueryGraph(document)
	echo := QueryEcho{
		Kind:     options.Kind,
		From:     options.From,
		To:       options.To,
		ID:       options.ID,
		MaxDepth: options.MaxDepth,
	}
	if len(options.EdgeTypes) > 0 {
		echo.EdgeTypes = SortedCapabilityCopy(options.EdgeTypes)
	}
	if len(options.States) > 0 {
		echo.States = SortedCapabilityCopy(options.States)
	}
	report := &QueryReport{
		ReportFormat: QueryReportFormat,
		Query:        echo,
		SourceDigest: document.Integrity.Digest,
		ContentTrust: ContentTrustRule,
		Results:      []QueryResultEntry{},
	}
	filter := newQueryFilter(options)
	if err := graph.requireSubjects(options); err != nil {
		return nil, err
	}
	switch options.Kind {
	case QueryBlastRadius:
		report.Results = graph.traversalResults(options.From, filter, options.MaxDepth, graph.reverseExpansion)
	case QueryGoverns:
		report.Results = graph.traversalResults(options.ID, filter, options.MaxDepth, graph.governsExpansion)
	case QueryOwners:
		report.Results = graph.ownerResults(options.ID, filter, options.MaxDepth)
	case QueryPath:
		report.Results, report.PathComplete = graph.pathResults(options.From, options.To, filter, options.MaxDepth)
	case QueryNode:
		report.Node = graph.nodeResult(options.ID)
	}
	return report, nil
}

func validateQueryOptions(options QueryOptions) error {
	switch options.Kind {
	case QueryBlastRadius, QueryGoverns, QueryOwners, QueryPath, QueryNode:
	default:
		return validationError(CodeEnvelope, "query.kind", fmt.Sprintf("unsupported query kind %q", options.Kind), nil)
	}
	if options.MaxDepth < 0 {
		return validationError(CodeEnvelope, "query.maxDepth", "must be zero or positive", nil)
	}
	for index, edgeType := range options.EdgeTypes {
		if err := validateTokenValue(edgeType); err != nil {
			return validationError(CodeEnvelope, fmt.Sprintf("query.edgeTypes[%d]", index), err.Error(), nil)
		}
	}
	for index, state := range options.States {
		if err := validateTokenValue(state); err != nil {
			return validationError(CodeEnvelope, fmt.Sprintf("query.states[%d]", index), err.Error(), nil)
		}
	}
	requiresSubject := options.Kind == QueryBlastRadius || options.Kind == QueryPath
	if requiresSubject && options.From == "" {
		return validationError(CodeGraph, "query.from", "is required", nil)
	}
	if options.Kind == QueryPath && options.To == "" {
		return validationError(CodeGraph, "query.to", "is required", nil)
	}
	if (options.Kind == QueryGoverns || options.Kind == QueryOwners || options.Kind == QueryNode) && options.ID == "" {
		return validationError(CodeGraph, "query.id", "is required", nil)
	}
	if len(options.EdgeTypes) > 0 && options.Kind != QueryBlastRadius && options.Kind != QueryPath {
		return validationError(CodeEnvelope, "query.edgeTypes", "applies only to blast-radius and path", nil)
	}
	if options.MaxDepth > 0 && options.Kind == QueryNode {
		return validationError(CodeEnvelope, "query.maxDepth", "does not apply to node", nil)
	}
	if options.States != nil && options.Kind == QueryNode {
		return validationError(CodeEnvelope, "query.states", "does not apply to node", nil)
	}
	return nil
}

// queryFilter restricts which relationships a traversal may cross.
type queryFilter struct {
	edgeTypes map[string]bool
	states    map[string]bool
}

func newQueryFilter(options QueryOptions) queryFilter {
	filter := queryFilter{}
	if len(options.EdgeTypes) > 0 {
		filter.edgeTypes = make(map[string]bool, len(options.EdgeTypes))
		for _, edgeType := range options.EdgeTypes {
			filter.edgeTypes[edgeType] = true
		}
	}
	if len(options.States) > 0 {
		filter.states = make(map[string]bool, len(options.States))
		for _, state := range options.States {
			filter.states[state] = true
		}
	}
	return filter
}

func (filter queryFilter) allows(relationship Relationship) bool {
	if filter.edgeTypes != nil && !filter.edgeTypes[relationship.Type] {
		return false
	}
	if filter.states != nil && !filter.states[relationship.State] {
		return false
	}
	return true
}

// queryStep is one traversal move: the crossed relationship and the reached
// resource ID.
type queryStep struct {
	edge Relationship
	node string
}

// queryGraph indexes a document for deterministic traversal. Expansion order
// is fully sorted, so breadth-first results are byte-stable across runs.
type queryGraph struct {
	byID              map[string]Resource
	outgoing          map[string][]Relationship
	incoming          map[string][]Relationship
	findingsBySubject map[string][]Finding
}

func newQueryGraph(document *Document) *queryGraph {
	graph := &queryGraph{
		byID:              make(map[string]Resource, len(document.Resources)),
		outgoing:          make(map[string][]Relationship, len(document.Resources)),
		incoming:          make(map[string][]Relationship, len(document.Resources)),
		findingsBySubject: make(map[string][]Finding, len(document.Resources)),
	}
	for _, resource := range document.Resources {
		graph.byID[resource.ID] = resource
	}
	for _, relationship := range document.Relationships {
		graph.outgoing[relationship.From] = append(graph.outgoing[relationship.From], relationship)
		graph.incoming[relationship.To] = append(graph.incoming[relationship.To], relationship)
	}
	for _, finding := range document.Findings {
		for _, subject := range finding.Subjects {
			graph.findingsBySubject[subject] = append(graph.findingsBySubject[subject], finding)
		}
	}
	return graph
}

// requireSubjects ensures every resource ID named by the query exists.
func (graph *queryGraph) requireSubjects(options QueryOptions) error {
	subjects := map[string]string{}
	switch options.Kind {
	case QueryBlastRadius:
		subjects["query.from"] = options.From
	case QueryPath:
		subjects["query.from"] = options.From
		subjects["query.to"] = options.To
	default:
		subjects["query.id"] = options.ID
	}
	for _, field := range []string{"query.from", "query.to", "query.id"} {
		id, required := subjects[field]
		if !required {
			continue
		}
		if _, exists := graph.byID[id]; !exists {
			return validationError(CodeGraph, field, fmt.Sprintf("%q does not identify a declared resource", id), nil)
		}
	}
	return nil
}

func sortQuerySteps(steps []queryStep) {
	sort.Slice(steps, func(i, j int) bool {
		if steps[i].node != steps[j].node {
			return steps[i].node < steps[j].node
		}
		if steps[i].edge.Type != steps[j].edge.Type {
			return steps[i].edge.Type < steps[j].edge.Type
		}
		if steps[i].edge.Scope != steps[j].edge.Scope {
			return steps[i].edge.Scope < steps[j].edge.Scope
		}
		return steps[i].edge.State < steps[j].edge.State
	})
}

// reverseExpansion walks relationships against their direction: everything
// that points at the current node.
func (graph *queryGraph) reverseExpansion(node string, filter queryFilter) []queryStep {
	steps := make([]queryStep, 0)
	for _, edge := range graph.incoming[node] {
		if filter.allows(edge) {
			steps = append(steps, queryStep{edge: edge, node: edge.From})
		}
	}
	sortQuerySteps(steps)
	return steps
}

// governsExpansion walks governed-by forward (subject to governor) and
// owns/constrains backward (owner or constraining resource to subject).
func (graph *queryGraph) governsExpansion(node string, filter queryFilter) []queryStep {
	steps := make([]queryStep, 0)
	for _, edge := range graph.outgoing[node] {
		if edge.Type == "governed-by" && filter.allows(edge) {
			steps = append(steps, queryStep{edge: edge, node: edge.To})
		}
	}
	for _, edge := range graph.incoming[node] {
		if (edge.Type == "owns" || edge.Type == "constrains") && filter.allows(edge) {
			steps = append(steps, queryStep{edge: edge, node: edge.From})
		}
	}
	sortQuerySteps(steps)
	return steps
}

// ownersExpansion walks owns/contains backward toward owners.
func (graph *queryGraph) ownersExpansion(node string, filter queryFilter) []queryStep {
	steps := make([]queryStep, 0)
	for _, edge := range graph.incoming[node] {
		if (edge.Type == "owns" || edge.Type == "contains") && filter.allows(edge) {
			steps = append(steps, queryStep{edge: edge, node: edge.From})
		}
	}
	sortQuerySteps(steps)
	return steps
}

// forwardExpansion walks relationships along their direction.
func (graph *queryGraph) forwardExpansion(node string, filter queryFilter) []queryStep {
	steps := make([]queryStep, 0)
	for _, edge := range graph.outgoing[node] {
		if filter.allows(edge) {
			steps = append(steps, queryStep{edge: edge, node: edge.To})
		}
	}
	sortQuerySteps(steps)
	return steps
}

// bfs performs a bounded breadth-first traversal. It returns each reached
// node's depth and discovery edge in deterministic discovery order.
func (graph *queryGraph) bfs(origin string, filter queryFilter, maxDepth int, expand func(string, queryFilter) []queryStep) ([]string, map[string]int, map[string]Relationship) {
	depths := map[string]int{origin: 0}
	via := make(map[string]Relationship)
	order := []string{origin}
	for frontier := []string{origin}; len(frontier) > 0; {
		depth := depths[frontier[0]]
		if maxDepth > 0 && depth >= maxDepth {
			break
		}
		next := make([]string, 0)
		for _, node := range frontier {
			for _, step := range expand(node, filter) {
				if _, seen := depths[step.node]; seen {
					continue
				}
				depths[step.node] = depth + 1
				via[step.node] = step.edge
				order = append(order, step.node)
				next = append(next, step.node)
			}
		}
		frontier = next
	}
	return order, depths, via
}

func (graph *queryGraph) traversalResults(origin string, filter queryFilter, maxDepth int, expand func(string, queryFilter) []queryStep) []QueryResultEntry {
	order, depths, via := graph.bfs(origin, filter, maxDepth, expand)
	results := make([]QueryResultEntry, 0, len(order)-1)
	for _, node := range order[1:] {
		resource := graph.byID[node]
		edge := newQueryEdge(via[node])
		results = append(results, QueryResultEntry{
			ID:            node,
			Kind:          resource.Kind,
			UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
			Depth:         depths[node],
			Via:           &edge,
		})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })
	return results
}

func (graph *queryGraph) ownerResults(origin string, filter queryFilter, maxDepth int) []QueryResultEntry {
	order, depths, via := graph.bfs(origin, filter, maxDepth, graph.ownersExpansion)
	results := make([]QueryResultEntry, 0)
	for _, node := range order[1:] {
		resource := graph.byID[node]
		if resource.Kind != "actor" && resource.Kind != "repository" {
			continue
		}
		edge := newQueryEdge(via[node])
		results = append(results, QueryResultEntry{
			ID:            node,
			Kind:          resource.Kind,
			UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
			Depth:         depths[node],
			Via:           &edge,
		})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })
	return results
}

func (graph *queryGraph) pathResults(origin, target string, filter queryFilter, maxDepth int) ([]QueryResultEntry, *bool) {
	_, depths, via := graph.bfs(origin, filter, maxDepth, graph.forwardExpansion)
	complete := false
	results := []QueryResultEntry{}
	if depth, reached := depths[target]; reached {
		complete = true
		chain := make([]QueryResultEntry, 0, depth+1)
		for node := target; node != origin; {
			resource := graph.byID[node]
			edge := newQueryEdge(via[node])
			chain = append(chain, QueryResultEntry{
				ID:            node,
				Kind:          resource.Kind,
				UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
				Depth:         depths[node],
				Via:           &edge,
			})
			node = via[node].From
		}
		resource := graph.byID[origin]
		chain = append(chain, QueryResultEntry{
			ID:            origin,
			Kind:          resource.Kind,
			UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
		})
		for left, right := 0, len(chain)-1; left < right; left, right = left+1, right-1 {
			chain[left], chain[right] = chain[right], chain[left]
		}
		results = chain
	}
	return results, &complete
}

func (graph *queryGraph) nodeResult(id string) *QueryNodeResult {
	resource := graph.byID[id]
	result := &QueryNodeResult{
		ID:            id,
		Kind:          resource.Kind,
		UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
		Edges:         []QueryIncidentEdge{},
		Findings:      []QueryNodeFinding{},
	}
	if resource.Version != "" {
		result.Version = sanitizeContextText(resource.Version, contextLabelRunes)
	}
	if resource.Ecosystem != "" {
		result.Ecosystem = sanitizeContextText(resource.Ecosystem, contextLabelRunes)
	}
	for _, edge := range graph.outgoing[id] {
		result.Edges = append(result.Edges, QueryIncidentEdge{Direction: "outgoing", QueryEdge: newQueryEdge(edge)})
	}
	for _, edge := range graph.incoming[id] {
		result.Edges = append(result.Edges, QueryIncidentEdge{Direction: "incoming", QueryEdge: newQueryEdge(edge)})
	}
	sort.Slice(result.Edges, func(i, j int) bool {
		if result.Edges[i].Direction != result.Edges[j].Direction {
			return result.Edges[i].Direction < result.Edges[j].Direction
		}
		left, right := result.Edges[i].QueryEdge, result.Edges[j].QueryEdge
		if left.From != right.From {
			return left.From < right.From
		}
		if left.To != right.To {
			return left.To < right.To
		}
		if left.Type != right.Type {
			return left.Type < right.Type
		}
		if left.Scope != right.Scope {
			return left.Scope < right.Scope
		}
		return left.State < right.State
	})
	findings := graph.findingsBySubject[id]
	sort.Slice(findings, func(i, j int) bool { return findings[i].ID < findings[j].ID })
	for _, finding := range findings {
		result.Findings = append(result.Findings, QueryNodeFinding{
			ID:             finding.ID,
			Severity:       finding.Severity,
			Status:         finding.Status,
			Confidence:     finding.Confidence,
			UntrustedTitle: sanitizeContextText(finding.Title, contextLabelRunes),
		})
	}
	return result
}

func newQueryEdge(relationship Relationship) QueryEdge {
	edge := QueryEdge{
		From:     relationship.From,
		To:       relationship.To,
		Type:     relationship.Type,
		State:    relationshipState(relationship),
		Evidence: make([]string, 0, len(relationship.Evidence)),
	}
	if relationship.Scope != "" {
		edge.Scope = sanitizeContextText(relationship.Scope, contextLabelRunes)
	}
	if confidence := relationshipConfidence(relationship); confidence != "" {
		edge.Confidence = confidence
	}
	sources := map[string]bool{}
	for _, item := range relationship.Evidence {
		if !sources[item.Source] {
			sources[item.Source] = true
			edge.Evidence = append(edge.Evidence, item.Source)
		}
	}
	sort.Strings(edge.Evidence)
	return edge
}
