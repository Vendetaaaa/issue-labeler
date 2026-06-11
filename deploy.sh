#!/bin/bash

# GitHub Issue Labeler Deployment Script
# This script helps deploy the application to various cloud platforms

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}GitHub Issue Labeler Deployment Helper${NC}\n"

# Check if required environment variables are set
check_env_vars() {
    local vars=("GITHUB_TOKEN" "GITHUB_OWNER" "GITHUB_REPO" "WEBHOOK_SECRET")
    for var in "${vars[@]}"; do
        if [ -z "${!var}" ]; then
            echo -e "${RED}Error: $var environment variable is not set${NC}"
            exit 1
        fi
    done
    echo -e "${GREEN}✓ All required environment variables are set${NC}\n"
}

# Build Docker image
build_docker() {
    echo -e "${YELLOW}Building Docker image...${NC}"
    docker build -t issue-labeler:latest .
    echo -e "${GREEN}✓ Docker image built successfully${NC}\n"
}

# Deploy to AWS ECS
deploy_ecs() {
    echo -e "${YELLOW}Deploying to AWS ECS...${NC}"
    
    # Push to ECR
    aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin $AWS_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com
    docker tag issue-labeler:latest $AWS_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/issue-labeler:latest
    docker push $AWS_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/issue-labeler:latest
    
    # Update ECS service (requires existing cluster and service)
    aws ecs update-service --cluster issue-labeler-cluster --service issue-labeler-service --force-new-deployment
    
    echo -e "${GREEN}✓ Deployed to AWS ECS${NC}\n"
}

# Deploy to Google Cloud Run
deploy_cloud_run() {
    echo -e "${YELLOW}Deploying to Google Cloud Run...${NC}"
    
    gcloud run deploy issue-labeler \
        --source . \
        --region us-central1 \
        --platform managed \
        --memory 512Mi \
        --cpu 1 \
        --set-env-vars GITHUB_TOKEN=$GITHUB_TOKEN,GITHUB_OWNER=$GITHUB_OWNER,GITHUB_REPO=$GITHUB_REPO,WEBHOOK_SECRET=$WEBHOOK_SECRET \
        --allow-unauthenticated
    
    echo -e "${GREEN}✓ Deployed to Google Cloud Run${NC}\n"
}

# Deploy to Azure Container Instances
deploy_azure() {
    echo -e "${YELLOW}Deploying to Azure Container Instances...${NC}"
    
    # Build and push to ACR
    az acr build --registry issuelabelerregistry --image issue-labeler:latest .
    
    # Create container instance
    az container create \
        --resource-group issue-labeler-rg \
        --name issue-labeler \
        --image issuelabelerregistry.azurecr.io/issue-labeler:latest \
        --ports 8080 \
        --environment-variables \
            GITHUB_TOKEN=$GITHUB_TOKEN \
            GITHUB_OWNER=$GITHUB_OWNER \
            GITHUB_REPO=$GITHUB_REPO \
            WEBHOOK_SECRET=$WEBHOOK_SECRET
    
    echo -e "${GREEN}✓ Deployed to Azure Container Instances${NC}\n"
}

# Deploy to Heroku
deploy_heroku() {
    echo -e "${YELLOW}Deploying to Heroku...${NC}"
    
    heroku login
    heroku create issue-labeler
    git push heroku main
    
    heroku config:set \
        GITHUB_TOKEN=$GITHUB_TOKEN \
        GITHUB_OWNER=$GITHUB_OWNER \
        GITHUB_REPO=$GITHUB_REPO \
        WEBHOOK_SECRET=$WEBHOOK_SECRET
    
    echo -e "${GREEN}✓ Deployed to Heroku${NC}\n"
}

# Display usage
usage() {
    echo -e "${YELLOW}Usage:${NC}"
    echo "  $0 [command]"
    echo ""
    echo -e "${YELLOW}Commands:${NC}"
    echo "  docker       - Build Docker image"
    echo "  ecs          - Deploy to AWS ECS"
    echo "  cloud-run    - Deploy to Google Cloud Run"
    echo "  azure        - Deploy to Azure Container Instances"
    echo "  heroku       - Deploy to Heroku"
    echo "  check        - Check environment variables only"
    echo ""
}

# Main
if [ $# -eq 0 ]; then
    usage
    exit 1
fi

case "$1" in
    docker)
        check_env_vars
        build_docker
        ;;
    ecs)
        check_env_vars
        build_docker
        deploy_ecs
        ;;
    cloud-run)
        check_env_vars
        deploy_cloud_run
        ;;
    azure)
        check_env_vars
        deploy_azure
        ;;
    heroku)
        check_env_vars
        deploy_heroku
        ;;
    check)
        check_env_vars
        ;;
    *)
        echo -e "${RED}Unknown command: $1${NC}"
        usage
        exit 1
        ;;
esac
