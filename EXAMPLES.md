# Example Usage & Configuration

## Label Rule Customization

### Adding Custom Rules

Edit `label_rules.json` to add domain-specific labels:

```json
{
  "label": "react-issue",
  "keywords": ["react", "component", "jsx", "hooks", "state management"],
  "score": 3
}
```

### Real-World Examples

#### E-commerce Platform
```json
[
  {
    "label": "payment-bug",
    "keywords": ["stripe", "payment", "checkout", "transaction", "billing"],
    "score": 3
  },
  {
    "label": "inventory",
    "keywords": ["stock", "inventory", "quantity", "warehouse", "sku"],
    "score": 2
  },
  {
    "label": "shipping",
    "keywords": ["delivery", "shipping", "courier", "tracking", "address"],
    "score": 2
  }
]
```

#### AI/ML Project
```json
[
  {
    "label": "model-training",
    "keywords": ["training", "neural network", "model", "dataset", "epoch"],
    "score": 3
  },
  {
    "label": "inference",
    "keywords": ["prediction", "inference", "model serving", "latency"],
    "score": 3
  },
  {
    "label": "data-pipeline",
    "keywords": ["etl", "data pipeline", "preprocessing", "feature engineering"],
    "score": 2
  }
]
```

## Advanced Configuration

### Priority-Based Labeling

Increase `score` for high-priority labels:

```json
{
  "label": "security-critical",
  "keywords": ["rce", "critical", "zero-day", "exploit"],
  "score": 5
}
```

### Multi-Word Keywords

Support phrases:

```json
{
  "label": "database-issue",
  "keywords": ["database connection", "sql error", "query timeout"],
  "score": 2
}
```

## Webhook Testing Examples

### Test with curl

```bash
# Bug issue
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Hub-Signature-256: sha256=..." \
  -d '{
    "action": "opened",
    "issue": {
      "number": 123,
      "title": "Bug: Payment processing crashes",
      "body": "When users try to checkout, the payment fails with an error"
    },
    "repository": {
      "name": "ecommerce",
      "owner": {"login": "mycompany"}
    }
  }'
```

### Test with Python

```python
import requests
import json

# Simulate GitHub webhook
webhook_url = "http://localhost:8080/webhook"

payload = {
    "action": "opened",
    "issue": {
        "number": 456,
        "title": "Feature: Add dark mode support",
        "body": "Implement dark theme for better UX"
    },
    "repository": {
        "name": "myapp",
        "owner": {"login": "myuser"}
    }
}

response = requests.post(webhook_url, json=payload)
print(response.json())
```

### Test with Node.js

```javascript
const http = require('http');

const payload = {
  action: 'opened',
  issue: {
    number: 789,
    title: 'Performance: API responses are slow',
    body: 'Database queries are taking too long'
  },
  repository: {
    name: 'api-server',
    owner: { login: 'dev-team' }
  }
};

const options = {
  hostname: 'localhost',
  port: 8080,
  path: '/webhook',
  method: 'POST',
  headers: {
    'Content-Type': 'application/json'
  }
};

const req = http.request(options, (res) => {
  console.log(`Status: ${res.statusCode}`);
  res.on('data', (d) => process.stdout.write(d));
});

req.write(JSON.stringify(payload));
req.end();
```

## Integration Patterns

### Pattern 1: Basic Setup
```
Issue Created → Webhook → Labeler → GitHub API → Label Applied
```

### Pattern 2: Multiple Repositories
```
Run multiple instances, each pointing to different repos:

Instance 1 → repo-frontend
Instance 2 → repo-backend
Instance 3 → repo-docs
```

### Pattern 3: With Message Queue
```
Issue → Webhook → Message Queue (RabbitMQ/Kafka) → Labeler → GitHub
(Decouples webhook processing from GitHub API)
```

### Pattern 4: With Logging Service
```
Issue → Webhook → Labeler → Logging (ELK/Datadog) → GitHub API
                      ↓
              Metrics & Alerts
```

## Performance Tuning

### Optimize Rule Matching

**Before (Slow):**
```json
{
  "keywords": ["a", "ab", "abc", "abcd", "abcde"],
  "score": 1
}
```

**After (Fast):**
```json
{
  "keywords": ["abcde"],  // Match most specific term
  "score": 1
}
```

### Batch Processing for High Volume

```go
// Process multiple issues concurrently
var wg sync.WaitGroup
for _, issue := range issues {
  wg.Add(1)
  go func(issue Issue) {
    defer wg.Done()
    applyLabelsToIssue(issue.Number, analyzer.AnalyzeIssue(...))
  }(issue)
}
wg.Wait()
```

## Monitoring & Analytics

### Track Label Application Rates

```go
var labelStats map[string]int

func trackLabel(label string) {
  labelStats[label]++
  log.Printf("Label applied: %s (total: %d)", label, labelStats[label])
}
```

### Log Unmatched Issues

```go
if len(suggestedLabels) == 0 {
  log.Printf("No labels for issue #%d: %s", issueNumber, title)
  // Send to unmatched queue for manual review
}
```

## Common Issues & Solutions

| Scenario | Solution |
|----------|----------|
| Label doesn't exist in repo | Create label first, then issue |
| Rate limit exceeded | Add backoff/retry logic |
| Webhook timeout | Move to async processing with queue |
| Keyword overlap (same label twice) | Deduplicate in code |
| False positives | Increase score threshold from 2 to 3+ |

## GitHub API Rate Limits

- **Unauthenticated**: 60 requests/hour
- **Authenticated**: 5,000 requests/hour
- **Check limits**: `curl https://api.github.com/rate_limit -H "Authorization: token YOUR_TOKEN"`

## Next Steps

1. **Customize rules** for your domain
2. **Test locally** with ngrok
3. **Deploy** to your platform
4. **Monitor** in production
5. **Iterate** based on results
