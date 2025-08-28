#!/bin/bash

# Real-Time Communication Analytics Platform Deployment Script
# This script deploys both backend and frontend to Vercel

set -e

echo "🚀 Starting deployment of Real-Time Communication Analytics Platform..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Vercel CLI is installed
if ! command -v vercel &> /dev/null; then
    print_error "Vercel CLI is not installed. Please install it first:"
    echo "npm install -g vercel"
    exit 1
fi

# Check if user is logged in to Vercel
if ! vercel whoami &> /dev/null; then
    print_error "Not logged in to Vercel. Please run 'vercel login' first."
    exit 1
fi

# Deploy Backend
print_status "Deploying backend..."
cd backend

# Install Go dependencies
print_status "Installing Go dependencies..."
go mod tidy

# Deploy to Vercel
print_status "Deploying backend to Vercel..."
BACKEND_URL=$(vercel --prod --yes | grep -o 'https://[^[:space:]]*' | head -1)

if [ -z "$BACKEND_URL" ]; then
    print_error "Failed to get backend URL from Vercel deployment"
    exit 1
fi

print_status "Backend deployed to: $BACKEND_URL"
cd ..

# Deploy Frontend
print_status "Deploying frontend..."
cd frontend

# Install Node.js dependencies
print_status "Installing Node.js dependencies..."
npm install

# Update environment variables with backend URL
print_status "Updating frontend configuration..."
sed -i.bak "s|https://your-backend-url.vercel.app|$BACKEND_URL|g" vercel.json
sed -i.bak "s|wss://your-backend-url.vercel.app|wss://${BACKEND_URL#https://}|g" vercel.json

# Build the project
print_status "Building frontend..."
npm run build

# Deploy to Vercel
print_status "Deploying frontend to Vercel..."
FRONTEND_URL=$(vercel --prod --yes | grep -o 'https://[^[:space:]]*' | head -1)

if [ -z "$FRONTEND_URL" ]; then
    print_error "Failed to get frontend URL from Vercel deployment"
    exit 1
fi

print_status "Frontend deployed to: $FRONTEND_URL"
cd ..

# Print deployment summary
echo ""
echo "🎉 Deployment completed successfully!"
echo ""
echo "📊 Deployment Summary:"
echo "  Backend URL:  $BACKEND_URL"
echo "  Frontend URL: $FRONTEND_URL"
echo ""
echo "🔗 Quick Links:"
echo "  Dashboard:     $FRONTEND_URL"
echo "  API Health:    $BACKEND_URL/health"
echo "  API Metrics:   $BACKEND_URL/metrics"
echo "  WebSocket:     wss://${BACKEND_URL#https://}/ws"
echo ""
echo "🧪 Test the deployment:"
echo "  curl -X POST $BACKEND_URL/webhook \\"
echo "    -H 'Content-Type: application/json' \\"
echo "    -d '{"
echo "      \"type\": \"sms\","
echo "      \"from\": \"+1234567890\","
echo "      \"to\": \"+0987654321\","
echo "      \"content\": \"Hello from deployment!\","
echo "      \"status\": \"sent\","
echo "      \"carrier\": \"Verizon\","
echo "      \"region\": \"US-East\","
echo "      \"cost\": 0.01"
echo "    }'"
echo ""
print_status "Deployment script completed!"
