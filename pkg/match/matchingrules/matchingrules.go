package matchingrules

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/poetic-systems/poem-core/pkg/normalization"
	"github.com/poetic-systems/poem-core/pkg/rules"
)

type Stage struct {
	Rules    rules.RuleSet
	Name     string
	Requires []string
}

type FlattenedMatchingRule struct {
	Rule  rules.FlattenedRule
	Stage string
}

type FlattenedMatchingRuleSet []FlattenedMatchingRule

type MatchingRules struct {
	stages         []Stage
	normalizations *normalization.NormalizationSequence
	flattenedRules FlattenedMatchingRuleSet
	rulesByStage   map[string]FlattenedMatchingRuleSet
	terminalStages map[string]bool
}

type MatchingRulesOpts struct {
	Normalizations *normalization.NormalizationSequence
}

type MatchingRulesOption func(*MatchingRulesOpts) error

func WithNormalizations(n *normalization.NormalizationSequence) MatchingRulesOption {
	return func(mr *MatchingRulesOpts) error {
		mr.Normalizations = n
		return nil
	}
}

var notFound = fmt.Errorf("stage not found")

// New creates a new MatchingRules instance, sorting stages and flattening rules.
func New(stages []Stage, opts ...MatchingRulesOption) (*MatchingRules, error) {
	mr := &MatchingRules{
		stages:       make([]Stage, len(stages)),
		rulesByStage: make(map[string]FlattenedMatchingRuleSet),
	}
	copy(mr.stages, stages)

	optionSet := &MatchingRulesOpts{}

	for _, optFn := range opts {
		err := optFn(optionSet)
		if err != nil {
			return nil, err
		}
	}

	mr.normalizations = optionSet.Normalizations

	// 1. Sort stages by dependency
	if err := mr.sortStages(); err != nil {
		return nil, err
	}

	// 2. Pre-calculate terminal stages
	mr.terminalStages = make(map[string]bool)
	for _, stg := range mr.stages {
		// start with the assumption that all stages are terminal...
		mr.terminalStages[stg.Name] = true
	}
	for _, stg := range mr.stages {
		for _, reqName := range stg.Requires {
			// ...then remove stages that appear as a dependency of another stage
			delete(mr.terminalStages, reqName)
		}
	}

	// 3. Flatten all rules and group them by stage.
	//
	// Label uniqueness is enforced per stage: within one stage a label
	// identifies a single hashed field, so two rules sharing a label there
	// would make that stage's hash keys ambiguous. Across stages the same
	// label is legitimate — §V.B stacks the generational-suffix check on
	// Category 1 and the Category 2 individual stage — but only when both
	// stages normalize it identically: the wire carries one hash per label,
	// so divergent sequences would silently disagree about what that hash
	// means.
	allFlattened := FlattenedMatchingRuleSet{}
	labelSeqs := make(map[string]*normalization.NormalizationSequence)
	for _, s := range mr.stages {
		mergedseq := make([]normalization.Normalization, 0)
		if mr.normalizations != nil && len(mr.normalizations.Seq) > 0 {
			mergedseq = append(mergedseq, mr.normalizations.Seq...)
			if s.Rules.Normalizations != nil && len(s.Rules.Normalizations.Seq) > 0 {
				mergedseq = append(mergedseq, s.Rules.Normalizations.Seq...)
			}
			s.Rules.Normalizations = &normalization.NormalizationSequence{Seq: mergedseq}
		}
		flatStgRules, err := s.Rules.Flatten()
		if err != nil {
			return nil, fmt.Errorf("failed to flatten rules for stage %q: %w", s.Name, err)
		}

		stageRules := FlattenedMatchingRuleSet{}
		seenrules := make(map[string]bool)
		for _, flatrule := range flatStgRules {
			if seenrules[flatrule.Label] {
				return nil, fmt.Errorf("multiple rules labeled %q detected in stage %q", flatrule.Label, s.Name)
			}
			seenrules[flatrule.Label] = true
			if prev, ok := labelSeqs[flatrule.Label]; ok && !reflect.DeepEqual(prev, s.Rules.Normalizations) {
				return nil, fmt.Errorf("label %q appears in multiple stages with different normalization sequences", flatrule.Label)
			}
			labelSeqs[flatrule.Label] = s.Rules.Normalizations
			fr := FlattenedMatchingRule{
				Rule:  flatrule,
				Stage: s.Name,
			}
			stageRules = append(stageRules, fr)
			allFlattened = append(allFlattened, fr)
		}
		mr.rulesByStage[s.Name] = stageRules
	}
	mr.flattenedRules = allFlattened

	return mr, nil
}

func (mr *MatchingRules) Stages() []Stage {
	return mr.stages
}

// GetRulesForStages returns the flattened rules for the specified stages.
// If names is empty or nil, it returns the flattened rules for all stages.
func (mr *MatchingRules) GetRulesForStages(names []string) (FlattenedMatchingRuleSet, error) {
	if len(names) == 0 {
		return mr.flattenedRules, nil
	}

	filtered := FlattenedMatchingRuleSet{}
	for _, name := range names {
		if rules, ok := mr.rulesByStage[name]; ok {
			filtered = append(filtered, rules...)
		}
	}
	return filtered, nil
}

// GetRulesForStage returns the flattened rules for a single stage.
func (mr *MatchingRules) GetRulesForStage(name string) (FlattenedMatchingRuleSet, error) {
	if rules, ok := mr.rulesByStage[name]; ok {
		return rules, nil
	}
	return nil, fmt.Errorf("stage %q not found", name)
}

// IsTerminal returns true if the stage is a terminal stage.
func (mr *MatchingRules) IsTerminal(name string) bool {
	return mr.terminalStages[name]
}

func (mr *MatchingRules) stageWithName(name string) (*Stage, error) {
	for i := range mr.stages {
		if mr.stages[i].Name == name {
			return &mr.stages[i], nil
		}
	}
	return nil, notFound
}

func (mr *MatchingRules) stageDependencies(stg *Stage, known map[string][]string) ([]string, error) {
	if len(stg.Name) == 0 {
		return nil, fmt.Errorf("stage has no name")
	}

	list, ok := known[stg.Name]
	if ok {
		if list != nil {
			return list, nil
		}
		return nil, fmt.Errorf("dependency cycle detected in matching rule stages at name %q", stg.Name)
	}

	known[stg.Name] = nil // sentinel
	if len(stg.Requires) == 0 {
		empty := make([]string, 0)
		known[stg.Name] = empty
		return empty, nil
	}

	foundMap := make(map[string]bool)
	for _, req := range stg.Requires {
		rstg, err := mr.stageWithName(req)
		if err != nil {
			return nil, fmt.Errorf("required stage %q error: %w", req, err)
		}
		required, err := mr.stageDependencies(rstg, known)
		if err != nil {
			return nil, err
		}
		for _, r := range required {
			foundMap[r] = true
		}
		foundMap[req] = true
	}

	found := make([]string, 0, len(foundMap))
	for k := range foundMap {
		found = append(found, k)
	}

	known[stg.Name] = found
	return found, nil
}

func (mr *MatchingRules) sortStages() error {
	seen := make(map[string]bool)
	known := make(map[string][]string)
	for i := range mr.stages {
		s := mr.stages[i]
		_, duplicate := seen[s.Name]
		if duplicate {
			return fmt.Errorf("multiple stages named %q detected", s.Name)
		}
		seen[s.Name] = true
		_, err := mr.stageDependencies(&s, known)
		if err != nil {
			return err
		}
	}

	slices.SortStableFunc(mr.stages, func(a, b Stage) int {
		aDeps := known[a.Name]
		bDeps := known[b.Name]

		// If B is in A's dependencies, B must come before A
		if slices.Contains(aDeps, b.Name) {
			return 1
		}
		// If A is in B's dependencies, A must come before B
		if slices.Contains(bDeps, a.Name) {
			return -1
		}

		// If no dependency relationship, use the number of dependencies as tie-breaker
		if len(aDeps) < len(bDeps) {
			return -1
		}
		if len(aDeps) > len(bDeps) {
			return 1
		}

		return 0
	})

	return nil
}
