package matchingrules

import (
	"fmt"
	"slices"

	"github.com/PortobelloAuth/go-opm-core/pkg/rules"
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
	Stages          []Stage
	flattenedStages FlattenedMatchingRuleSet
}

/*
1. select a target stage
2. record the stage as "seen"
3. find it in our list of stages
4. look at the stage's requires list
5. for each item in the requires list recurse
5a. error on require loop
record the order

Treat this as a stable sort function, comparing A and B:
1. walk A's dependency list as above; if B appears, B sorts first
  - store complete dependency lists as an optimization during the process

2. if A has fewer dependencies in its complete list than B, A sorts first
  - technically we don't care about ties, but maintain original order
*/
var notFound = fmt.Errorf("stage not found")

func (mr *MatchingRules) stageWithName(name string) (*Stage, error) {
	for _, stg := range mr.Stages {
		if stg.Name == name {
			return &stg, nil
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
		// we're already trying to resolve dependencies for this stage, meaning
		// there is a dependency cycle.
		return nil, fmt.Errorf("dependency cycle detected in matching rule stages at name %q", stg.Name)
	}

	// set the stg.Name key to nil as a sentinel value that indicates
	// that the list of dependencies is in the process of being
	// resolved for that name
	known[stg.Name] = nil

	if len(stg.Requires) == 0 {
		// nothing to resolve, just send an empty list
		empty := make([]string, 0)
		known[stg.Name] = empty
		return empty, nil
	}

	found := make([]string, 0)
	for _, req := range stg.Requires {
		rstg, err := mr.stageWithName(req)
		if err != nil {
			return nil, fmt.Errorf("required stage %q error: %w", req, err)
		}
		required, err := mr.stageDependencies(rstg, known)
		if err != nil {
			// just return the not found error for the stage that wasn't found
			return nil, err
		}
		found = append(found, required...)
	}

	known[stg.Name] = found
	return found, nil
}

func (mr *MatchingRules) flatten(stages ...string) (FlattenedMatchingRuleSet, error) {
	stageMap := make(map[string]Stage, 0)

	// TODO: handle psuedo-stages for blocking vs. matching and "finished"
	// TODO: sort the stages by dependency
	known := make(map[string][]string, 0)
	for _, stg := range mr.Stages {
		_, exists := stageMap[stg.Name]
		if exists {
			return nil, fmt.Errorf("unexpected duplicate stage name: %s", stg.Name)
		}
		stageMap[stg.Name] = stg
		// the goal is to get all of the stages processed in the known map, rather
		// than to handle the specific stage return values here.
		_, err := mr.stageDependencies(&stg, known)
		if err != nil {
			return nil, fmt.Errorf("error processing matching rule stages: %w", err)
		}
	}

	// get FlattenedRuleSets for the named stages (or all if nil)
	frs := FlattenedMatchingRuleSet{}
	// TODO: our matcher needs to keep track of whether the hash it is building up has used a fuzzy
	// value already of not. This likely implies that Rules have the ability to run some logic
	// before using a demographicalt - checking the stage, whether fuzzy vlaues have been used, etc.
	for _, s := range mr.Stages {
		if len(stages) == 0 || slices.Contains(stages, s.Name) {
			flatStgRules, err := s.Rules.Flatten()
			if err != nil {
				return nil, err
			}
			for _, flatrule := range flatStgRules {
				// NOTE: we are using a specialized type that carries both the flat rule and the stage name.
				// The stage name doesn't make sense as part of the rule.FlattenedRule itself because the
				// rules package doesn't know about stages and flattened rules are built up from the RuleSet
				// tree. But we need the stages here, at the top level, to help sort out what we're working
				// on and when.
				frs = append(frs, FlattenedMatchingRule{
					Rule:  flatrule,
					Stage: s.Name,
				})
			}
		}
	}
	return frs, nil
}
