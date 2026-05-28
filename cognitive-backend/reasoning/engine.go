package reasoning

import (
	"context"
	"fmt"
	"time"

	"dintal.io/ontology/oag"
)

type EngineConfig struct {
	Extractor IntentExtractor
	Planner   *Planner
	OAG       OAGClient
	Rules     RuleEvaluator
	Answers   AnswerBuilder
	Now       func() time.Time
}

type Engine struct {
	extractor IntentExtractor
	planner   *Planner
	oag       OAGClient
	rules     RuleEvaluator
	answers   AnswerBuilder
	now       func() time.Time
}

func NewEngine(cfg EngineConfig) *Engine {
	planner := cfg.Planner
	if planner == nil {
		planner = NewPlanner()
	}
	rules := cfg.Rules
	if rules == nil {
		rules = DeterministicRuleEvaluator{}
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Engine{extractor: cfg.Extractor, planner: planner, oag: cfg.OAG, rules: rules, answers: cfg.Answers, now: now}
}

func (e *Engine) Ask(ctx context.Context, query string) (AskResult, error) {
	if e.extractor == nil {
		return AskResult{}, fmt.Errorf("intent extractor is nil")
	}
	if e.oag == nil {
		return AskResult{}, fmt.Errorf("oag client is nil")
	}
	intent, err := e.extractor.Extract(ctx, query)
	if err != nil {
		return AskResult{}, err
	}
	if intent.UserQuery == "" {
		intent.UserQuery = query
	}
	plan, err := e.planner.Plan(intent)
	if err != nil {
		return AskResult{}, err
	}

	results := map[string]*oag.OAGQueryResult{}
	trace := ReasoningTrace{TraceID: "reason_trace_" + nonEmpty(intent.IntentID, "001"), UserQuery: query, Intent: intent, Plan: plan, AnswerID: "answer_" + nonEmpty(intent.IntentID, "001"), CreatedAt: e.now()}
	var lastEval RuleEvaluation
	for _, step := range plan.Steps {
		switch step.Type {
		case StepOAGQuery:
			result, err := e.oag.BusinessGraphQuery(ctx, step.OAGQuery)
			if err != nil {
				return AskResult{}, err
			}
			results[step.StepID] = result
			trace.OAGQueries = append(trace.OAGQueries, OAGQueryTrace{QueryID: step.StepID, QueryType: string(step.OAGQuery.QueryType), ResultRefs: resultRefs(result), ResultCount: resultCount(result)})
		case StepRuleEval:
			lastEval, err = e.rules.Evaluate(ctx, step.RuleID, results)
			if err != nil {
				return AskResult{}, err
			}
			trace.RuleEvaluations = append(trace.RuleEvaluations, lastEval)
			if lastEval.Status == RuleStatusNeedsEvidence {
				trace.GapSignals = append(trace.GapSignals, BuildGapSignal(intent, plan, missingQueryID(results), "object_search", nil))
			}
		case StepGapSignal:
			trace.GapSignals = append(trace.GapSignals, BuildGapSignal(intent, plan, step.StepID, "object_search", nil))
		}
	}
	answer := e.answers.FromRule(intent, lastEval, results)
	return AskResult{Answer: answer, Trace: trace}, nil
}

func resultRefs(result *oag.OAGQueryResult) []string {
	if result == nil {
		return nil
	}
	var refs []string
	for _, object := range result.Objects {
		refs = append(refs, object.ObjectID)
	}
	for _, relation := range result.Relations {
		refs = append(refs, relation.RelationID)
	}
	return refs
}

func resultCount(result *oag.OAGQueryResult) int {
	if result == nil {
		return 0
	}
	return len(result.Objects) + len(result.Relations)
}

func missingQueryID(results map[string]*oag.OAGQueryResult) string {
	for id, result := range results {
		if resultCount(result) == 0 {
			return id
		}
	}
	return "q_001"
}
