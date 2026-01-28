#!/bin/bash

# AWS IAM Setup Guide for aws-mcp-server
# Run these commands as an IAM user with IAM administrative permissions

echo "Step 1: Create IAM policy for aws-mcp-server"
echo "==========================================="
echo ""
echo "Run this command as an admin user:"
echo ""
echo 'aws iam create-policy \'
echo '  --policy-name aws-mcp-server-policy \'
echo '  --policy-document file:///Users/maxca/aiops-projects/aws-mcp-server/scripts/iam-policy-full.json'
echo ""
echo "Copy the policy ARN from the output, it will look like:"
echo "arn:aws:iam::534471514058:policy/aws-mcp-server-policy"
echo ""

echo "Step 2: Attach policy to maxc user"
echo "=================================="
echo ""
echo "Run this command with the policy ARN from Step 1:"
echo ""
echo 'aws iam attach-user-policy \'
echo '  --user-name maxc \'
echo '  --policy-arn arn:aws:iam::534471514058:policy/aws-mcp-server-policy'
echo ""

echo "Step 3: Verify policy attachment"
echo "================================="
echo ""
echo "aws iam list-user-policies --user-name maxc"
echo ""
echo "or"
echo ""
echo "aws iam list-attached-user-policies --user-name maxc"
echo ""

echo "Step 4: Test permissions"
echo "======================="
echo ""
echo "aws ec2 describe-instances --profile maxc"
echo ""
