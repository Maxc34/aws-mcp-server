#!/bin/bash

# AWS MCP Server - Run with IAM User (maxc)
# This script runs the MCP server using maxc IAM user credentials

set -e

echo "=========================================="
echo "AWS MCP Server - IAM User Authentication"
echo "=========================================="
echo ""

# Step 1: Verify credentials are configured
echo "Step 1: Verifying maxc IAM user credentials..."
echo ""

if grep -q "aws_access_key_id" ~/.aws/credentials 2>/dev/null; then
    echo "✅ AWS credentials file found"
else
    echo "❌ AWS credentials file not found at ~/.aws/credentials"
    echo "   Please ensure credentials are configured"
    exit 1
fi

# Step 2: Set the profile and region
echo "Step 2: Configuring AWS profile..."
echo ""

export AWS_PROFILE=maxc
export AWS_REGION=eu-west-1

echo "✅ AWS_PROFILE set to: maxc"
echo "✅ AWS_REGION set to: eu-west-1"
echo ""

# Step 3: Verify credentials work
echo "Step 3: Verifying AWS credentials..."
echo ""

CALLER_IDENTITY=$(aws sts get-caller-identity --profile maxc 2>&1)
if [ $? -eq 0 ]; then
    echo "✅ AWS credentials verified:"
    echo "$CALLER_IDENTITY"
    echo ""
else
    echo "❌ Failed to verify credentials"
    echo "   Error: $CALLER_IDENTITY"
    exit 1
fi

# Step 4: Check if binary exists
echo "Step 4: Checking MCP server binary..."
echo ""

if [ ! -f "./bin/aws-mcp-server" ]; then
    echo "❌ Binary not found at ./bin/aws-mcp-server"
    echo "   Run: bash scripts/build.sh"
    exit 1
fi

echo "✅ Binary found: ./bin/aws-mcp-server"
echo ""

# Step 5: Start the server
echo "=========================================="
echo "Step 5: Starting AWS MCP Server"
echo "=========================================="
echo ""
echo "Server starting with:"
echo "  Profile: $AWS_PROFILE"
echo "  Region: $AWS_REGION"
echo "  User: maxc"
echo ""
echo "Server is ready to accept MCP requests"
echo "Press Ctrl+C to stop"
echo ""
echo "To test in another terminal:"
echo "  cd /Users/maxca/aiops-projects/aws-mcp-server"
echo "  go run examples/test_client.go"
echo ""
echo "=========================================="
echo ""

# Run the server
AWS_PROFILE=maxc AWS_REGION=eu-west-1 ./bin/aws-mcp-server
