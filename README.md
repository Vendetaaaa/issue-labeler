# Automated GitHub Issue Labeler

Automatically labels GitHub issues using keyword matching. Built in Go, runs as a webhook listener.

## Quick Start

### 1. Setup
```bash
git clone <repo-url>
cd issue-labeler
go mod download
```

### 2. Configure Environment
```bash
export GITHUB_TOKEN="ghp_xxx"      # Get from GitHub Settings
export GITHUB_OWNER="your-username"
export GITHUB_REPO="your-repo"
export WEBHOOK_SECRET="secret"
```

### 3. Run
```bash
go build -o issue-labeler && ./issue-labeler
# Server starts on port 8080
```

## GitHub Webhook Setup

1. Go to **Settings → Webhooks → Add webhook**
2. Set **Payload URL**: `https://your-server:8080/webhook`
3. Set **Secret**: Same as `WEBHOOK_SECRET`
4. Select **Events**: Issues
5. Click **Add webhook**

## Label Rules

Edit `label_rules.json` to customize keywords:

```json
{
  "label": "bug",
  "keywords": ["crash", "error", "broken"],
  "score": 3
}
```

**How it works:**
- Analyzes issue title + body
- Counts keyword matches
- Labels with score ≥ 2 are applied

## Default Labels

`bug`, `feature`, `documentation`, `frontend`, `backend`, `performance`, `security`, `testing`, `dependencies`, `infra`

## Testing

```bash
go test -v ./...
```

## Deployment

### Docker
```bash
docker build -t issue-labeler .
docker run -p 8080:8080 -e GITHUB_TOKEN=ghp_xxx -e GITHUB_OWNER=username -e GITHUB_REPO=repo issue-labeler
```

### Cloud Run
```bash
gcloud run deploy issue-labeler --source . --set-env-vars GITHUB_TOKEN=ghp_xxx,GITHUB_OWNER=username,GITHUB_REPO=repo
```

## API Endpoints

- `GET /health` - Health check
- `POST /webhook` - GitHub webhook handler

## Security

- Use `WEBHOOK_SECRET` for signature verification
- Store token in secrets manager
- Use HTTPS in production

## Troubleshooting

**Webhook not triggered?** Check payload URL is public HTTPS  
**Labels not applied?** Verify token has `repo` scope and labels exist  
**High errors?** Check GitHub API rate limits

## License

MIT

