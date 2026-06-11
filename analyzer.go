package main

import (
	"encoding/json"
	"log"
	"os"
	"strings"
)

// LabelRule - a rule that says if you see these keywords, probably this label
type LabelRule struct {
	Label    string   `json:"label"`
	Keywords []string `json:"keywords"`
	Score    int      `json:"score"`
}

// IssueAnalyzer - the brain of the operation, figures out what label to use
type IssueAnalyzer struct {
	rules []LabelRule
}

// NewIssueAnalyzer - creates the analyzer thing, loads rules from file or uses defaults
func NewIssueAnalyzer(rulesFile string) (*IssueAnalyzer, error) {
	var rules []LabelRule

	// try to load custom rules from file if it exists
	if _, err := os.Stat(rulesFile); err == nil {
		data, err := os.ReadFile(rulesFile)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(data, &rules); err != nil {
			return nil, err
		}

		log.Printf("Loaded %d label rules from %s", len(rules), rulesFile)
	} else {
		// if no file, just use the built-in rules that we wrote
		rules = getDefaultRules()
		log.Printf("Using %d default label rules", len(rules))
	}

	return &IssueAnalyzer{
		rules: rules,
	}, nil
}

// AnalyzeIssue - looks at the issue text and figures out which labels fit
func (a *IssueAnalyzer) AnalyzeIssue(title, body string) []string {
	// mash the title and body together so we can search through it
	content := strings.ToLower(title + " " + body)

	// create a scoreboard for each label
	labelScores := make(map[string]int)

	for _, rule := range a.rules {
		score := 0
		for _, keyword := range rule.Keywords {
			// count how many times each keyword shows up in the issue text idk
			keyword = strings.ToLower(keyword)
			count := strings.Count(content, keyword)
			score += count * rule.Score
		}

		if score > 0 {
			labelScores[rule.Label] += score
		}
	}

	// only pick labels that scored high enough (at least 2 points)
	var suggestedLabels []string
	threshold := 2 // magic number: if score is below this, we ignore it

	for label, score := range labelScores {
		if score >= threshold {
			suggestedLabels = append(suggestedLabels, label)
		}
	}

	return suggestedLabels
}

// getDefaultRules - list of all the keywords we know about, what is this honestly
func getDefaultRules() []LabelRule {
	return []LabelRule{
		{
			Label: "bug",
			Keywords: []string{
				"crash", "error", "broken", "fix", "fail", "issue", "bug",
				"panic", "exception", "wrong", "bug fix", "not working",
			},
			Score: 3,
		},
		{
			Label: "documentation",
			Keywords: []string{
				"docs", "documentation", "readme", "example", "tutorial",
				"guide", "comment", "docstring", "explain", "describe",
			},
			Score: 3,
		},
		{
			Label: "feature",
			Keywords: []string{
				"feature", "add", "implement", "new", "enhancement",
				"capability", "support", "addition", "request",
			},
			Score: 3,
		},
		{
			Label: "frontend",
			Keywords: []string{
				"ui", "ux", "button", "form", "dialog", "css", "html",
				"react", "vue", "angular", "frontend", "visual", "display",
				"component", "interface", "theme", "style",
			},
			Score: 2,
		},
		{
			Label: "backend",
			Keywords: []string{
				"api", "server", "backend", "database", "db", "query",
				"endpoint", "rest", "graphql", "middleware", "authentication",
				"postgres", "mysql", "mongodb", "redis",
			},
			Score: 2,
		},
		{
			Label: "performance",
			Keywords: []string{
				"slow", "performance", "speed", "optimize", "lag",
				"timeout", "memory", "cpu", "latency", "benchmark",
			},
			Score: 3,
		},
		{
			Label: "security",
			Keywords: []string{
				"security", "vulnerability", "xss", "sql", "injection",
				"auth", "token", "password", "encrypt", "vulnerable",
			},
			Score: 3,
		},
		{
			Label: "testing",
			Keywords: []string{
				"test", "unit", "integration", "e2e", "coverage",
				"mock", "jest", "mocha", "chai", "pytest",
			},
			Score: 2,
		},
		{
			Label: "dependencies",
			Keywords: []string{
				"dependency", "dependencies", "npm", "pip", "maven",
				"cargo", "go mod", "version", "upgrade", "update",
			},
			Score: 2,
		},
		{
			Label: "infra",
			Keywords: []string{
				"docker", "kubernetes", "ci/cd", "github actions",
				"deploy", "infrastructure", "devops", "terraform",
				"aws", "azure", "gcp", "container",
			},
			Score: 2,
		},
	}
}
