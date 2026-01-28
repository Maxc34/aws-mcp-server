#!/bin/bash

# AWS MCP Server - SSO Setup and Execution Guide

echo "=========================================="
echo "AWS MCP Server with SSO Authentication"
echo "=========================================="
echo ""

# Step 1: Authenticate with SSO
echo "Step 1: Authenticating with AWS SSO..."
echo ""
echo "Running: aws sso login --profile Max"
echo ""

aws sso login --profile Max

# Check if authentication was successful
if [ $? -ne 0 ]; then
    echo "❌ SSO authentication failed"
    exit 1
fi

echo "✅ SSO authentication successful"
echo ""

# Step 2: Verify credentials
echo "Step 2: Verifying AWS credentials..."
echo ""

CALLER_IDENTITY=$(aws sts get-caller-identity --profile Max 2>&1)
if [ $? -eq 0 ]; then
    echo "✅ AWS credentials verified:"
    echo "$CALLER_IDENTITY"
    echo ""
else
    echo "❌ Failed to verify credentials"
    exit 1
fi

# Step 3: Set the profile for the server
echo "Step 3: Starting AWS MCP Server with Max profile..."
echo ""

export AWS_PROFILE=Max
export AWS_REGION=eu-west-1

# Step 4: Run the server
echo "Starting server..."
echo ""

./bin/aws-mcp-server

