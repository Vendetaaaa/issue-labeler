package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// Config - where we stick all the stuff the app needs to run
type Config struct {
	Port           string
	GitHubToken    string
	WebhookSecret  string
	Owner          string
	Repo           string
	LabelRulesFile string
}

// IssueEvent - basically what GitHub yells at us when someone opens an issue idk
type IssueEvent struct {
	Action string `json:"action"`
	Issue  struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	} `json:"issue"`
	Repository struct {
		Name  string `json:"name"`
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
	} `json:"repository"`
}

var (
	config Config
	analyzer *IssueAnalyzer
	githubClient *github.Client
)

func initializeApp() error {
	// grab all the settings from environment variables
	config = Config{
		Port:           getEnv("PORT", "8080"),
		GitHubToken:    getEnv("GITHUB_TOKEN", ""),
		WebhookSecret:  getEnv("WEBHOOK_SECRET", ""),
		Owner:          getEnv("GITHUB_OWNER", ""),
		Repo:           getEnv("GITHUB_REPO", ""),
		LabelRulesFile: getEnv("LABEL_RULES_FILE", "label_rules.json"),
	}

	// make sure we actually have the important stuff, dont want to fail later
	if config.GitHubToken == "" {
		return fmt.Errorf("GITHUB_TOKEN environment variable is required")
	}
	if config.Owner == "" || config.Repo == "" {
		return fmt.Errorf("GITHUB_OWNER and GITHUB_REPO environment variables are required")
	}

	// set up the GitHub API client so we can talk to them
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: config.GitHubToken},
	)
	tc := oauth2.NewClient(context.Background(), ts)
	githubClient = github.NewClient(tc)

	// boot up the analyzer that figures out what labels to use
	var err error
	analyzer, err = NewIssueAnalyzer(config.LabelRulesFile)
	if err != nil {
		return fmt.Errorf("failed to initialize analyzer: %w", err)
	}

	return nil
}

func main() {
	if err := initializeApp(); err != nil {
		log.Fatalf("Application initialization failed: %v", err)
	}

	http.HandleFunc("/webhook", handleWebhook)
	http.HandleFunc("/health", handleHealth)

	log.Printf("Starting GitHub Issue Labeler on port %s", config.Port)
	log.Printf("Listening for webhooks for %s/%s", config.Owner, config.Repo)

	if err := http.ListenAndServe(":"+config.Port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// check if github is actually sending this and not some random hacker idk
	if config.WebhookSecret != "" {
		if err := verifySignature(r, config.WebhookSecret); err != nil {
			log.Printf("Signature verification failed: %v", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	// turn the json into something we can understand
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var event IssueEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "Failed to parse webhook payload", http.StatusBadRequest)
		return
	}

	// we only care about new issues, if someone edited it or closed it whatever
	if event.Action != "opened" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Event ignored (not an open issue)"})
		return
	}

	log.Printf("Processing issue #%d: %s", event.Issue.Number, event.Issue.Title)

	// let the magic algorithm figure out what labels this issue should get
	suggestedLabels := analyzer.AnalyzeIssue(event.Issue.Title, event.Issue.Body)

	if len(suggestedLabels) == 0 {
		log.Printf("No labels suggested for issue #%d", event.Issue.Number)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "No labels suggested"})
		return
	}

	// actually stick those labels on the issue in GitHub
	if err := applyLabelsToIssue(event.Issue.Number, suggestedLabels); err != nil {
		log.Printf("Failed to apply labels to issue #%d: %v", event.Issue.Number, err)
		http.Error(w, "Failed to apply labels", http.StatusInternalServerError)
		return
	}

	log.Printf("Applied labels to issue #%d: %v", event.Issue.Number, suggestedLabels)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Labels applied successfully",
		"labels":  suggestedLabels,
		"issue":   event.Issue.Number,
	})
}

func applyLabelsToIssue(issueNumber int, labels []string) error {
	ctx := context.Background()

	// tell github to add these labels to the issue
	_, _, err := githubClient.Issues.AddLabelsToIssue(
		ctx,
		config.Owner,
		config.Repo,
		issueNumber,
		labels,
	)

	return err
}

func getEnv(key, defaultValue string) string {
	// get an environment variable or just use the default if its not there
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}



// aramzamzam aramzamzam gulil gulil aramzamzam aramzamzam :crying: