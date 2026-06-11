package main

import (
	"testing"
)

func TestAnalyzeIssueBug(t *testing.T) {
	analyzer, err := NewIssueAnalyzer("label_rules.json")
	if err != nil {
		analyzer, _ = NewIssueAnalyzer("nonexistent.json")
	}

	title := "Application crashes on startup"
	body := "The app fails with a panic error"

	labels := analyzer.AnalyzeIssue(title, body)

	if len(labels) == 0 {
		t.Errorf("Expected labels for bug, got empty")
	}

	hasLabel := false
	for _, label := range labels {
		if label == "bug" {
			hasLabel = true
			break
		}
	}

	if !hasLabel {
		t.Errorf("Expected 'bug' label, got %v", labels)
	}
}

func TestAnalyzeIssueFeature(t *testing.T) {
	analyzer, err := NewIssueAnalyzer("label_rules.json")
	if err != nil {
		analyzer, _ = NewIssueAnalyzer("nonexistent.json")
	}

	title := "Add support for dark mode"
	body := "Implement a new feature to support dark theme"

	labels := analyzer.AnalyzeIssue(title, body)

	hasLabel := false
	for _, label := range labels {
		if label == "feature" {
			hasLabel = true
			break
		}
	}

	if !hasLabel {
		t.Errorf("Expected 'feature' label, got %v", labels)
	}
}

func TestAnalyzeIssueDocumentation(t *testing.T) {
	analyzer, err := NewIssueAnalyzer("label_rules.json")
	if err != nil {
		analyzer, _ = NewIssueAnalyzer("nonexistent.json")
	}

	title := "Improve API documentation"
	body := "We need to add more examples and better explanation"

	labels := analyzer.AnalyzeIssue(title, body)

	hasLabel := false
	for _, label := range labels {
		if label == "documentation" {
			hasLabel = true
			break
		}
	}

	if !hasLabel {
		t.Errorf("Expected 'documentation' label, got %v", labels)
	}
}

func TestAnalyzeIssueSecurity(t *testing.T) {
	analyzer, err := NewIssueAnalyzer("label_rules.json")
	if err != nil {
		analyzer, _ = NewIssueAnalyzer("nonexistent.json")
	}

	title := "SQL injection vulnerability in user search"
	body := "The search endpoint is vulnerable to SQL injection attacks"

	labels := analyzer.AnalyzeIssue(title, body)

	hasLabel := false
	for _, label := range labels {
		if label == "security" {
			hasLabel = true
			break
		}
	}

	if !hasLabel {
		t.Errorf("Expected 'security' label, got %v", labels)
	}
}

func TestAnalyzeIssueMultipleLabels(t *testing.T) {
	analyzer, err := NewIssueAnalyzer("label_rules.json")
	if err != nil {
		analyzer, _ = NewIssueAnalyzer("nonexistent.json")
	}

	title := "Performance bug in React component rendering"
	body := "The component is slow and should be optimized for better UI responsiveness"

	labels := analyzer.AnalyzeIssue(title, body)

	if len(labels) == 0 {
		t.Errorf("Expected multiple labels, got empty")
	}

	t.Logf("Got labels: %v", labels)
}
