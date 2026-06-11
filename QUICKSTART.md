# Quick Start Guide

## 5-Minute Setup

### Step 1: Clone and Install

```bash
cd issue-labeler
go mod download
```

### Step 2: Create .env File

```bash
cp .env.example .env
```

Edit `.env` with your GitHub credentials:
```bash
GITHUB_TOKEN=ghp_your_token_here
GITHUB_OWNER=your-username
GITHUB_REPO=your-repo
WEBHOOK_SECRET=your-secret
```

### Step 3: Run Locally

```bash
go run main.go analyzer.go security.go
```

Server will start on `http://localhost:8080`

### Step 4: Configure GitHub Webhook

1. Go to your repository: **Settings → Webhooks**
2. Click **Add webhook**
3. Set:
   - Payload URL: `https://your-domain:8080/webhook`
   - Content type: `application/json`
   - Secret: `your-secret` (from .env)
   - Events: **Issues**
   - Active: ✓

### Step 5: Test It

Create a new issue with keywords like "bug crashes error" - it should be auto-labeled!

## Testing Webhook Locally

### Using ngrok for local testing

```bash
# Install ngrok: https://ngrok.com/download
ngrok http 8080

# Copy the forwarding URL (e.g., https://abc123.ngrok.io)
# Use this as your webhook URL: https://abc123.ngrok.io/webhook
```

### Using curl to simulate webhook

```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "action": "opened",
    "issue": {
      "number": 1,
      "title": "Bug: application crashes",
      "body": "The app fails to start with an error"
    },
    "repository": {
      "name": "my-repo",
      "owner": {"login": "username"}
    }
  }'
```

## Docker Deployment

### Build and Run with Docker

```bash
# Build image
docker build -t issue-labeler .

# Run container
docker run -p 8080:8080 \
  -e GITHUB_TOKEN="ghp_..." \
  -e GITHUB_OWNER="username" \
  -e GITHUB_REPO="repo" \
  -e WEBHOOK_SECRET="secret" \
  issue-labeler
```

### Using Docker Compose

```bash
docker-compose up -d
```

## Monitoring and Logs

### Check service health

```bash
curl http://localhost:8080/health
# Output: {"status":"healthy"}
```

### View logs

```bash
# In local run
tail -f issue-labeler.log

# In Docker
docker logs github-issue-labeler -f
```

## Common Issues

| Issue | Solution |
|-------|----------|
| Webhook not triggering | Verify URL is public HTTPS and firewall allows port 443 |
| Labels not applied | Check GitHub token has `repo` scope and labels exist in repo |
| 401 Unauthorized | Verify GITHUB_TOKEN is correct and hasn't expired |
| Signature verification failed | Ensure WEBHOOK_SECRET matches GitHub webhook secret |

## Next Steps

1. **Customize Labels**: Edit `label_rules.json` to add your own rules
2. **Add More Rules**: Extend the keyword list for better classification
3. **Deploy**: Use Docker or deploy to cloud (AWS, Azure, Google Cloud)
4. **Monitor**: Set up logging and alerting for production
5. **Optimize**: Fine-tune scoring weights based on results

## Resources

- [GitHub Webhook Documentation](https://docs.github.com/en/developers/webhooks-and-events/webhooks)
- [GitHub API Client Library](https://github.com/google/go-github)
- [Go http Documentation](https://golang.org/pkg/net/http/)
