package api

import (
	"cmp"
	"fmt"
	"regexp"
	"unicode/utf8"
)

// - Topics: 1–10 of them; each `key` matches `^[a-z][a-z0-9_]{0,31}$` and is unique; `label` is 1–50 characters.
// - Nodes: 1–200; `node_id` unique and 0 … 2⁵³−1; `name` 1–100 characters; `type` is `home`, `workplace` or `third_space`. Each `connected` entry: not itself, no duplicates, an existing node, and that node lists this one back (edges go both ways).
// - People: 1–1000; `person_id` unique; `name` 1–100 characters; `start_node` exists; willingness and susceptibility in [0, 1]; `opinions` has exactly the topic keys (none missing, none extra); each value in [−1, 1], confidence in [0, 1].
// - Relationships: observer and observee both exist and differ; each (observer, observee) pair appears once; familiarity in [0, 1]; judgement in [−1, 1].

const (
	maxNameLen     = 100
	maxSeed        = 1<<53 - 1 // largest 64 bit integer
	maxFramesLimit = 100000
	maxTopics      = 10
	maxLabelLen    = 50
	maxNodes       = 200
	maxPeople      = 1000
)

var (
	topicKeyRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	nodeTypes  = []string{"home", "workplace", "third_space"}
)

func Validate(in *Input) []string {
	var violations []string

	violations = append(violations, CheckTopics(in)...)

	return violations
}

func appendViolation(vs []string, v string) []string {
	if v != "" {
		vs = append(vs, v)
	}
	return vs
}
func inRange[T cmp.Ordered](val, low, high T) bool {
	return val >= low && val <= high
}
// Checks list sizes
func countRange(path string, n, low, high int) string  {
	if !inRange(n, low, high) {
		return fmt.Sprintf("%s: must have %d...%d entries, got %d", path, low, high, n)
	}
	return ""
}
// Checks if a number is within a range
func unitRange(path string, n, low, high float64) string  {
	if !inRange(n, low, high) {
		return fmt.Sprintf("%s: must be in [%g, %g] entries, got %g", path, low, high, n)
	}
	return ""
}
// Checks the sizes of strings
func textRange(path, s string, low, high int) string  {
	if n := utf8.RuneCountInString(s); !inRange(n, low, high) {
		return fmt.Sprintf("%s: must be %d..%d characters, got %d", path, low, high, n)
	}
	return ""
}

func CheckTopics(in *Input) []string {
	var v []string

	// Check count
	v = appendViolation(v, countRange("topics", len(in.Topics), 0, maxTopics))
	// Check keys
	for i, topic := range in.Topics {
		path := fmt.Sprintf("topics[%d]", i)
		if !topicKeyRE.MatchString(topic.Key) {
			result := fmt.Sprintf("%s.key: must match %s, got %q", path, topicKeyRE, topic.Key)
			v = appendViolation(v, result)
		}
	}

	return v
}
