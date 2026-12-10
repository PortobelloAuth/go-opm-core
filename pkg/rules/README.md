# Rules and RuleSets

Open Person Matching networks employ rule sets that define the matching criteria
for the network. A RuleSet is a tree-like graph data structure with a root
RuleSet containing Rules and, optionally, Normalizations to be applied to those
Rules. A Rule contains Demographics that it acts on. A Rule may also contain
another RuleSet; this enables the composition of Rules.

- Network settings adopt RuleSets
- RuleSets are made up of matching Rules
- Rules may contain a list of RuleDemographics or a RuleSet, not both
- If any Rule in a RuleSet matches it is considered a match
- All RuleDemographics must match for a Rule to match
- RuleSets may employ global Normalizations that are applied to all
  RuleDemographics before their own Normalizations apply
- Rules must encode:
  - Normalizations employed
  - Fuzzy matching logic allowed
  - Source demographic data
- A Rule compares the output of the demographic data, with normalizations
  applied, split in to a fuzzy matching set, and then used to generate a hash or
  challenge

### Constraints

Constraints are a special type of Rule within a RuleSet that function as negative match conditions. A constraint is applied only if a positive match for the containing RuleSet or Stage has already been established.

A constraint rule triggers a negation (denying the match) if and only if:
1. The component exists in both the calculated demographics and the comparison demographics.
2. The resulting hashes for that component do not match.

If a component is missing from either the calculated or comparison demographics, the constraint does not trigger.
