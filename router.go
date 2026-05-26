package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Rule maps a prompt prefix to a named handler.
type Rule struct {
	Prefix  string
	Handler string
}

// Router selects the longest matching rule for a prompt.
type Router struct {
	rules []Rule
}

// NewRouter validates rules and returns a router sorted by prefix length.
func NewRouter(rules []Rule) (*Router, error) {
	seen := make(map[string]bool, len(rules))
	normalized := make([]Rule, 0, len(rules))
	for _, rule := range rules {
		prefix := strings.TrimSpace(rule.Prefix)
		handler := strings.TrimSpace(rule.Handler)
		if !strings.HasPrefix(prefix, "/") {
			return nil, fmt.Errorf("rule prefix %q must start with /", prefix)
		}
		if handler == "" {
			return nil, fmt.Errorf("rule %q has empty handler", prefix)
		}
		if seen[prefix] {
			return nil, fmt.Errorf("duplicate rule prefix %q", prefix)
		}
		seen[prefix] = true
		normalized = append(normalized, Rule{Prefix: prefix, Handler: handler})
	}
	sort.SliceStable(normalized, func(i, j int) bool {
		if len(normalized[i].Prefix) == len(normalized[j].Prefix) {
			return normalized[i].Prefix < normalized[j].Prefix
		}
		return len(normalized[i].Prefix) > len(normalized[j].Prefix)
	})
	return &Router{rules: normalized}, nil
}

// LoadRouter reads rules from a file.
func LoadRouter(path string) (*Router, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return ParseRules(file)
}

// ParseRules reads one prefix=handler pair per line.
func ParseRules(r io.Reader) (*Router, error) {
	scanner := bufio.NewScanner(r)
	rules := make([]Rule, 0, 8)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		prefix, handler, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected prefix=handler", lineNo)
		}
		rules = append(rules, Rule{Prefix: prefix, Handler: handler})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, fmt.Errorf("no rules found")
	}
	return NewRouter(rules)
}

// Match returns the longest rule whose prefix starts the prompt.
func (r *Router) Match(prompt string) (Rule, bool) {
	for _, rule := range r.rules {
		if strings.HasPrefix(prompt, rule.Prefix) {
			return rule, true
		}
	}
	return Rule{}, false
}

// Rules returns a copy of the active rules.
func (r *Router) Rules() []Rule {
	out := make([]Rule, len(r.rules))
	copy(out, r.rules)
	return out
}
