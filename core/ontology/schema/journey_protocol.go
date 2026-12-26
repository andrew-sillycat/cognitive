package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	JourneyDefinitionSchemaVersion = "cognitive.journey-definition/v1"
	JourneyInstanceSchemaVersion   = "cognitive.journey-instance/v1"
	MaxConditionDepth              = 32
)

// ContextBlockType is a typed reference into an existing ontology/AIP asset.
// JourneyDefinition.context_bindings never embeds a second copy of the asset.
type ContextBlockType string

const (
	ContextBlockOAGScope  ContextBlockType = "oag_scope"
	ContextBlockPolicy    ContextBlockType = "policy"
	ContextBlockTool      ContextBlockType = "tool"
	ContextBlockSkill     ContextBlockType = "skill"
	ContextBlockResponse  ContextBlockType = "response"
	ContextBlockGlossary  ContextBlockType = "glossary"
	ContextBlockWorkflow  ContextBlockType = "workflow"
	ContextBlockMemory    ContextBlockType = "memory"
	ContextBlockKnowledge ContextBlockType = "knowledge"
)

func ValidContextBlockType(raw string) bool {
	switch ContextBlockType(strings.TrimSpace(raw)) {
	case ContextBlockOAGScope, ContextBlockPolicy, ContextBlockTool, ContextBlockSkill,
		ContextBlockResponse, ContextBlockGlossary, ContextBlockWorkflow, ContextBlockMemory, ContextBlockKnowledge:
		return true
	default:
		return false
	}
}

// JourneyContextBinding conditionally binds an existing versioned asset to a
// Journey. A binding narrows context or capabilities; it never grants access.
type JourneyContextBinding struct {
	BlockType string           `yaml:"block_type" json:"block_type"`
	Ref       string           `yaml:"ref" json:"ref"`
	When      ConditionExpr    `yaml:"when" json:"when"`
	Required  bool             `yaml:"required,omitempty" json:"required,omitempty"`
	OAGScope  *JourneyOAGScope `yaml:"oag_scope,omitempty" json:"oag_scope,omitempty"`
}

// JourneyOAGScope is the data/evidence visibility ceiling for one binding.
type JourneyOAGScope struct {
	EntityTypes         []JourneyOAGEntityScope   `yaml:"entity_types,omitempty" json:"entity_types,omitempty"`
	RelationTypes       []JourneyOAGRelationScope `yaml:"relation_types,omitempty" json:"relation_types,omitempty"`
	MaterialCodes       []string                  `yaml:"material_codes,omitempty" json:"material_codes,omitempty"`
	ExcludedProperties  []string                  `yaml:"excluded_properties,omitempty" json:"excluded_properties,omitempty"`
	ExcludedEntityTypes []string                  `yaml:"excluded_entity_types,omitempty" json:"excluded_entity_types,omitempty"`
}

type JourneyOAGEntityScope struct {
	EntityType string   `yaml:"entity_type" json:"entity_type"`
	Properties []string `yaml:"properties,omitempty" json:"properties,omitempty"`
}

type JourneyOAGRelationScope struct {
	RelationType string   `yaml:"relation_type" json:"relation_type"`
	SourceTypes  []string `yaml:"source_types,omitempty" json:"source_types,omitempty"`
	TargetTypes  []string `yaml:"target_types,omitempty" json:"target_types,omitempty"`
}

// JourneyGoalDef is a canonical goal-level stage. It describes milestones and
// verified advancement conditions, not mandatory workflow steps.
type JourneyGoalStage struct {
	ID          string          `yaml:"id" json:"id"`
	Name        string          `yaml:"name,omitempty" json:"name,omitempty"`
	Description string          `yaml:"description,omitempty" json:"description,omitempty"`
	Objective   string          `yaml:"objective,omitempty" json:"objective,omitempty"`
	WaitFor     *JourneyWaitDef `yaml:"wait_for,omitempty" json:"wait_for,omitempty"`
	AdvanceWhen *ConditionExpr  `yaml:"advance_when,omitempty" json:"advance_when,omitempty"`
	NextStages  []string        `yaml:"next_stages,omitempty" json:"next_stages,omitempty"`
	Terminal    bool            `yaml:"terminal,omitempty" json:"terminal,omitempty"`
}

// JourneyOutcomeSpec declares verifiable terminal conditions. Unknown always
// blocks completion, regardless of input.
type JourneyOutcomeSpec struct {
	Success          *ConditionExpr `yaml:"success,omitempty" json:"success,omitempty"`
	Failure          *ConditionExpr `yaml:"failure,omitempty" json:"failure,omitempty"`
	Escalation       *ConditionExpr `yaml:"escalation,omitempty" json:"escalation,omitempty"`
	Cancellation     *ConditionExpr `yaml:"cancellation,omitempty" json:"cancellation,omitempty"`
	RequiredEvidence []string       `yaml:"required_evidence,omitempty" json:"required_evidence,omitempty"`
	OutcomeEvents    []string       `yaml:"outcome_events,omitempty" json:"outcome_events,omitempty"`
	UnknownPolicy    string         `yaml:"unknown_policy,omitempty" json:"unknown_policy,omitempty"`
}

// TruthValue is the only result type for Journey condition evaluation.
type TruthValue string

const (
	TruthTrue    TruthValue = "true"
	TruthFalse   TruthValue = "false"
	TruthUnknown TruthValue = "unknown"
)

func (v TruthValue) String() string { return string(v) }

func (v TruthValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(v))
}

func (v *TruthValue) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*v = ParseTruthValue(raw)
	return nil
}

func ParseTruthValue(raw string) TruthValue {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true":
		return TruthTrue
	case "false":
		return TruthFalse
	default:
		return TruthUnknown
	}
}

func TruthNot(v TruthValue) TruthValue {
	switch v {
	case TruthTrue:
		return TruthFalse
	case TruthFalse:
		return TruthTrue
	default:
		return TruthUnknown
	}
}

func TruthAll(values ...TruthValue) TruthValue {
	if len(values) == 0 {
		return TruthUnknown
	}
	out := TruthTrue
	for _, v := range values {
		switch v {
		case TruthFalse:
			return TruthFalse
		case TruthUnknown:
			out = TruthUnknown
		}
	}
	return out
}

func TruthAny(values ...TruthValue) TruthValue {
	if len(values) == 0 {
		return TruthUnknown
	}
	out := TruthFalse
	for _, v := range values {
		switch v {
		case TruthTrue:
			return TruthTrue
		case TruthUnknown:
			out = TruthUnknown
		}
	}
	return out
}

// ConditionExpr is a declarative, finite condition tree. Arbitrary scripts and
// natural-language expressions are intentionally unsupported.
type ConditionExpr struct {
	All               []ConditionExpr             `yaml:"all,omitempty" json:"all,omitempty"`
	Any               []ConditionExpr             `yaml:"any,omitempty" json:"any,omitempty"`
	Not               *ConditionExpr              `yaml:"not,omitempty" json:"not,omitempty"`
	Fact              *FactComparePredicate       `yaml:"fact_compare,omitempty" json:"fact_compare,omitempty"`
	Evidence          *EvidencePresentPredicate   `yaml:"evidence_present,omitempty" json:"evidence_present,omitempty"`
	StageIn           []string                    `yaml:"stage_in,omitempty" json:"stage_in,omitempty"`
	ReceiptOrDecision *ReceiptOrDecisionPredicate `yaml:"receipt_or_decision_state,omitempty" json:"receipt_or_decision_state,omitempty"`
}

func (e ConditionExpr) IsZero() bool {
	return len(e.All) == 0 && len(e.Any) == 0 && e.Not == nil && e.Fact == nil &&
		e.Evidence == nil && len(e.StageIn) == 0 && e.ReceiptOrDecision == nil
}

func (e ConditionExpr) OperatorCount() int {
	n := 0
	if len(e.All) > 0 {
		n++
	}
	if len(e.Any) > 0 {
		n++
	}
	if e.Not != nil {
		n++
	}
	if e.Fact != nil {
		n++
	}
	if e.Evidence != nil {
		n++
	}
	if len(e.StageIn) > 0 {
		n++
	}
	if e.ReceiptOrDecision != nil {
		n++
	}
	return n
}

func (e ConditionExpr) ValidateShape() error {
	return e.validateShape(0)
}

func (e ConditionExpr) validateShape(depth int) error {
	if depth > MaxConditionDepth {
		return fmt.Errorf("condition_expr nesting exceeds %d levels", MaxConditionDepth)
	}
	if e.OperatorCount() != 1 {
		return errors.New("condition_expr must contain exactly one operator")
	}
	if e.Not != nil {
		return e.Not.validateShape(depth + 1)
	}
	for _, child := range e.All {
		if err := child.validateShape(depth + 1); err != nil {
			return err
		}
	}
	for _, child := range e.Any {
		if err := child.validateShape(depth + 1); err != nil {
			return err
		}
	}
	if e.Fact != nil {
		if strings.TrimSpace(e.Fact.PropertyRef) == "" {
			return errors.New("fact_compare.property_ref is required")
		}
		switch strings.ToLower(strings.TrimSpace(e.Fact.Operator)) {
		case "not_null", "is_null", "exists":
		case "eq", "ne", "gt", "gte", "lt", "lte", "in", "not_in":
			if e.Fact.Value == nil {
				return errors.New("fact_compare.value is required")
			}
		default:
			return fmt.Errorf("unsupported fact_compare operator %q", e.Fact.Operator)
		}
	}
	if e.Evidence != nil && strings.TrimSpace(e.Evidence.MaterialCode) == "" {
		return errors.New("evidence_present.material_code is required")
	}
	if e.ReceiptOrDecision != nil {
		p := e.ReceiptOrDecision
		if (strings.TrimSpace(p.ActionRef) == "") == (strings.TrimSpace(p.DecisionRef) == "") {
			return errors.New("receipt_or_decision_state requires action_ref or decision_ref")
		}
		if strings.TrimSpace(p.State) == "" {
			return errors.New("receipt_or_decision_state.state is required")
		}
	}
	return nil
}

type FactComparePredicate struct {
	ObjectRef   string `yaml:"object_ref,omitempty" json:"object_ref,omitempty"` // $tracked_object, $subject, or Type:ID
	PropertyRef string `yaml:"property_ref" json:"property_ref"`
	Operator    string `yaml:"operator" json:"operator"`
	Value       any    `yaml:"value,omitempty" json:"value,omitempty"`
}

// Decode integral literals before an interface{} round-trip can round them.
// Use native integers so YAML publication does not turn them into strings.
func (p *FactComparePredicate) UnmarshalJSON(data []byte) error {
	type predicate FactComparePredicate
	var decoded predicate
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(&decoded); err != nil {
		return err
	}
	normalize := func(value any) (any, error) {
		n, ok := value.(json.Number)
		if !ok {
			return value, nil
		}
		if intLiteralRe.MatchString(n.String()) {
			return n.Int64()
		}
		return n.Float64()
	}
	var err error
	if list, ok := decoded.Value.([]any); ok {
		for k, v := range list {
			list[k], err = normalize(v)
			if err != nil {
				return err
			}
		}
	} else if decoded.Value, err = normalize(decoded.Value); err != nil {
		return err
	}
	*p = FactComparePredicate(decoded)
	return nil
}

type EvidencePresentPredicate struct {
	MaterialCode string `yaml:"material_code" json:"material_code"`
}

type ReceiptOrDecisionPredicate struct {
	ActionRef   string `yaml:"action_ref,omitempty" json:"action_ref,omitempty"`
	DecisionRef string `yaml:"decision_ref,omitempty" json:"decision_ref,omitempty"`
	State       string `yaml:"state" json:"state"`
}

type EvidenceAvailability string

const (
	EvidenceValid      EvidenceAvailability = "valid"
	EvidenceInvalid    EvidenceAvailability = "invalid"
	EvidenceMissing    EvidenceAvailability = "missing"
	EvidenceExpired    EvidenceAvailability = "expired"
	EvidenceUnverified EvidenceAvailability = "unverified"
	EvidenceConflict   EvidenceAvailability = "conflict"
	EvidenceUnknown    EvidenceAvailability = "unknown"
)

type ConditionEvaluationContext struct {
	Stage          string
	TrackedObject  ObjectRef
	Subject        ObjectRef
	Facts          map[string]any
	Evidence       map[string]EvidenceAvailability
	ActionReceipts map[string]string
	DecisionStates map[string]string
}

// EvaluateCondition is total: missing, unverified, expired or conflicting
// inputs propagate TruthUnknown instead of collapsing to false/pass.
func EvaluateCondition(expr *ConditionExpr, ctx ConditionEvaluationContext) TruthValue {
	if expr == nil || expr.ValidateShape() != nil {
		return TruthUnknown
	}
	if len(expr.All) > 0 {
		values := make([]TruthValue, 0, len(expr.All))
		for i := range expr.All {
			values = append(values, EvaluateCondition(&expr.All[i], ctx))
		}
		return TruthAll(values...)
	}
	if len(expr.Any) > 0 {
		values := make([]TruthValue, 0, len(expr.Any))
		for i := range expr.Any {
			values = append(values, EvaluateCondition(&expr.Any[i], ctx))
		}
		return TruthAny(values...)
	}
	if expr.Not != nil {
		return TruthNot(EvaluateCondition(expr.Not, ctx))
	}
	if expr.Fact != nil {
		return evaluateFact(expr.Fact, ctx)
	}
	if expr.Evidence != nil {
		state, ok := ctx.Evidence[strings.TrimSpace(expr.Evidence.MaterialCode)]
		if !ok {
			return TruthUnknown
		}
		switch state {
		case EvidenceValid:
			return TruthTrue
		case EvidenceInvalid:
			return TruthFalse
		default:
			return TruthUnknown
		}
	}
	if len(expr.StageIn) > 0 {
		if strings.TrimSpace(ctx.Stage) == "" {
			return TruthUnknown
		}
		for _, stage := range expr.StageIn {
			if strings.TrimSpace(stage) == ctx.Stage {
				return TruthTrue
			}
		}
		return TruthFalse
	}
	if expr.ReceiptOrDecision != nil {
		p := expr.ReceiptOrDecision
		key := strings.TrimSpace(p.ActionRef)
		states := ctx.ActionReceipts
		if strings.TrimSpace(p.DecisionRef) != "" {
			key = strings.TrimSpace(p.DecisionRef)
			states = ctx.DecisionStates
		}
		if key == "" || states == nil {
			return TruthUnknown
		}
		actual, ok := states[key]
		if !ok || strings.TrimSpace(actual) == "" {
			return TruthUnknown
		}
		if strings.EqualFold(strings.TrimSpace(actual), strings.TrimSpace(p.State)) {
			return TruthTrue
		}
		return TruthFalse
	}
	return TruthUnknown
}

func evaluateFact(p *FactComparePredicate, ctx ConditionEvaluationContext) TruthValue {
	value, ok := lookupConditionFact(p.ObjectRef, p.PropertyRef, ctx)
	op := strings.ToLower(strings.TrimSpace(p.Operator))
	if !ok {
		return TruthUnknown
	}
	switch op {
	case "exists":
		return TruthTrue
	case "is_null":
		if value == nil {
			return TruthTrue
		}
		return TruthFalse
	case "not_null":
		if value == nil || strings.TrimSpace(fmt.Sprint(value)) == "" {
			return TruthFalse
		}
		return TruthTrue
	case "eq":
		if value == nil {
			return TruthUnknown
		}
		return truthBool(compareEqual(value, p.Value))
	case "ne":
		if value == nil {
			return TruthUnknown
		}
		return truthBool(!compareEqual(value, p.Value))
	case "gt", "gte", "lt", "lte":
		left, okLeft := numericValue(value)
		right, okRight := numericValue(p.Value)
		if !okLeft || !okRight {
			return TruthUnknown
		}
		cmp := left.Cmp(right)
		switch op {
		case "gt":
			return truthBool(cmp > 0)
		case "gte":
			return truthBool(cmp >= 0)
		case "lt":
			return truthBool(cmp < 0)
		default:
			return truthBool(cmp <= 0)
		}
	case "in", "not_in":
		items, okItems := sliceValue(p.Value)
		if !okItems || len(items) == 0 || value == nil {
			return TruthUnknown
		}
		found := false
		for _, item := range items {
			if compareEqual(value, item) {
				found = true
				break
			}
		}
		if op == "in" {
			return truthBool(found)
		}
		return truthBool(!found)
	default:
		return TruthUnknown
	}
}

func lookupConditionFact(objectRef, propertyRef string, ctx ConditionEvaluationContext) (any, bool) {
	propertyRef = strings.TrimSpace(propertyRef)
	objectRef = strings.TrimSpace(objectRef)
	if propertyRef == "" || ctx.Facts == nil {
		return nil, false
	}
	refs := []string{objectRef}
	switch objectRef {
	case "", "$tracked_object", "tracked":
		if ctx.TrackedObject.Type != "" || ctx.TrackedObject.ID != "" {
			refs = append(refs, ctx.TrackedObject.Type+":"+ctx.TrackedObject.ID)
		}
	case "$subject", "subject":
		if ctx.Subject.Type != "" || ctx.Subject.ID != "" {
			refs = append(refs, ctx.Subject.Type+":"+ctx.Subject.ID)
		}
	}
	for _, ref := range refs {
		if ref == "" {
			continue
		}
		for _, key := range []string{
			ref + "." + propertyRef,
			ref + ":" + propertyRef,
		} {
			if value, ok := ctx.Facts[key]; ok {
				return value, true
			}
		}
	}
	if value, ok := ctx.Facts[propertyRef]; ok && (objectRef == "" || objectRef == "$tracked_object" || objectRef == "tracked") {
		return value, true
	}
	return nil, false
}

func truthBool(v bool) TruthValue {
	if v {
		return TruthTrue
	}
	return TruthFalse
}

func compareEqual(left, right any) bool {
	if l, ok := numericValue(left); ok {
		if r, ok := numericValue(right); ok {
			return l.Cmp(r) == 0
		}
	}
	if lb, ok := boolValue(left); ok {
		if rb, ok := boolValue(right); ok {
			return lb == rb
		}
	}
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return strings.TrimSpace(fmt.Sprint(left)) == strings.TrimSpace(fmt.Sprint(right))
}

// Retain all int64 money_fen digits. Bound decimal exponents before parsing.
var journeyNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]{1,3})?$`)

func numericValue(v any) (*big.Rat, bool) {
	text := strings.TrimSpace(fmt.Sprint(v))
	if len(text) > 128 || !journeyNumber.MatchString(text) {
		return nil, false
	}
	return new(big.Rat).SetString(text)
}

func boolValue(v any) (bool, bool) {
	switch b := v.(type) {
	case bool:
		return b, true
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(b))
		return parsed, err == nil
	default:
		return false, false
	}
}

func sliceValue(v any) ([]any, bool) {
	if v == nil {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

// JourneyRefParts decomposes a typed, version-locked reference URI.
type JourneyRefParts struct {
	BlockType ContextBlockType
	ID        string
	Version   string
}

func ParseJourneyRef(blockType, raw string) (JourneyRefParts, error) {
	bt := ContextBlockType(strings.TrimSpace(blockType))
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return JourneyRefParts{}, errors.New("binding ref is required")
	}
	if !ValidContextBlockType(string(bt)) {
		return JourneyRefParts{}, fmt.Errorf("unsupported context block type %q", blockType)
	}
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok || strings.TrimSpace(rest) == "" {
		return JourneyRefParts{}, fmt.Errorf("binding ref %q must use <type>://<id>[@<version>]", raw)
	}
	rest = strings.TrimSpace(rest)
	if strings.Contains(rest, "://") || strings.HasPrefix(rest, "/") || strings.HasSuffix(rest, "/") {
		return JourneyRefParts{}, fmt.Errorf("binding ref %q contains an empty or malformed path", raw)
	}
	id, version := rest, ""
	if strings.Count(rest, "@") > 1 {
		return JourneyRefParts{}, fmt.Errorf("binding ref %q has more than one version separator", raw)
	}
	if at := strings.LastIndex(rest, "@"); at >= 0 {
		if at == 0 || at == len(rest)-1 {
			return JourneyRefParts{}, fmt.Errorf("binding ref %q has an empty id or version", raw)
		}
		id = strings.TrimSpace(rest[:at])
		version = strings.TrimSpace(rest[at+1:])
	}
	if !validJourneyRefID(id) {
		return JourneyRefParts{}, fmt.Errorf("binding ref %q has an invalid id", raw)
	}
	if version != "" && !validJourneyRefVersion(version) {
		return JourneyRefParts{}, fmt.Errorf("binding ref %q has an invalid version", raw)
	}
	switch bt {
	case ContextBlockPolicy:
		if scheme != "rule" {
			return JourneyRefParts{}, fmt.Errorf("policy binding must use rule://, got %q", raw)
		}
		if version == "" {
			return JourneyRefParts{}, fmt.Errorf("policy binding %q must pin an exact version", raw)
		}
	case ContextBlockTool:
		switch scheme {
		case "function":
			if version == "" {
				return JourneyRefParts{}, fmt.Errorf("tool binding %q must pin an exact version", raw)
			}
		case "action":
			if version != "" {
				return JourneyRefParts{}, fmt.Errorf("action binding %q is pinned by the published model and must not carry @version", raw)
			}
		default:
			return JourneyRefParts{}, fmt.Errorf("tool binding must use function://<id>@<version> or action://<id>, got %q", raw)
		}
	case ContextBlockSkill:
		if scheme != "skill" {
			return JourneyRefParts{}, fmt.Errorf("skill binding must use skill://, got %q", raw)
		}
		if version == "" {
			return JourneyRefParts{}, fmt.Errorf("skill binding %q must pin an exact version", raw)
		}
	case ContextBlockResponse:
		if scheme != "skill" {
			return JourneyRefParts{}, fmt.Errorf("response binding must use skill://, got %q", raw)
		}
		if version == "" {
			return JourneyRefParts{}, fmt.Errorf("response binding %q must pin an exact version", raw)
		}
	case ContextBlockOAGScope:
		if scheme != "oag_scope" {
			return JourneyRefParts{}, fmt.Errorf("oag_scope binding must use oag_scope://, got %q", raw)
		}
	case ContextBlockGlossary:
		if scheme != "glossary" {
			return JourneyRefParts{}, fmt.Errorf("glossary binding must use glossary://, got %q", raw)
		}
	case ContextBlockWorkflow:
		if scheme != "workflow" {
			return JourneyRefParts{}, fmt.Errorf("workflow binding must use workflow://, got %q", raw)
		}
		if version == "" {
			return JourneyRefParts{}, fmt.Errorf("workflow binding %q must pin an exact version", raw)
		}
	case ContextBlockMemory:
		if scheme != "memory" {
			return JourneyRefParts{}, fmt.Errorf("memory binding must use memory://, got %q", raw)
		}
		if version == "" {
			return JourneyRefParts{}, fmt.Errorf("memory binding %q must pin an exact version", raw)
		}
	case ContextBlockKnowledge:
		if scheme != "knowledge" {
			return JourneyRefParts{}, fmt.Errorf("knowledge binding must use knowledge://, got %q", raw)
		}
		if version == "" {
			return JourneyRefParts{}, fmt.Errorf("knowledge binding %q must pin an exact version", raw)
		}
	}
	return JourneyRefParts{BlockType: bt, ID: id, Version: version}, nil
}

// ParseActionRef extracts an action id from action://<id>. Actions are
// unversioned ontology contracts and are pinned through the published model.
func ParseActionRef(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	scheme, id, ok := strings.Cut(raw, "://")
	if !ok || scheme != "action" || !validActionID(id) {
		return "", fmt.Errorf("action ref %q must use action://<id>", raw)
	}
	return id, nil
}

func validJourneyRefID(id string) bool {
	if id == "" || strings.TrimSpace(id) != id || strings.ContainsAny(id, " \t\r\n\\?#@") {
		return false
	}
	for _, segment := range strings.Split(id, "/") {
		if segment == "" || strings.TrimSpace(segment) != segment {
			return false
		}
	}
	return true
}

var exactJourneyVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?$`)

func validJourneyRefVersion(version string) bool { return exactJourneyVersion.MatchString(version) }

func validActionID(id string) bool {
	return id != "" && strings.TrimSpace(id) == id && strings.Trim(id, "/") == id &&
		!strings.ContainsAny(id, "/@\\?# \t\r\n")
}

func (c *ConditionExpr) UnmarshalYAML(node *yaml.Node) error {
	type raw ConditionExpr
	var decoded raw
	if err := node.Decode(&decoded); err != nil {
		return err
	}
	*c = ConditionExpr(decoded)
	return nil
}
