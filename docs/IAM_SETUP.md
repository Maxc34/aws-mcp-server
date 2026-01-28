# AWS IAM Setup for aws-mcp-server

## Problem
The `maxc` IAM user doesn't have permissions to access EC2 resources needed for the aws-mcp-server.

## Solution
Attach the appropriate IAM policy to the `maxc` user. There are two ways to do this:

### Option 1: Attach Managed Policy (Recommended)

This requires admin access to your AWS account.

```bash
# Step 1: Create the policy
aws iam create-policy \
  --policy-name aws-mcp-server-policy \
  --policy-document file://scripts/iam-policy.json

# Copy the policy ARN from the output
# It will look like: arn:aws:iam::534471514058:policy/aws-mcp-server-policy

# Step 2: Attach to the maxc user
aws iam attach-user-policy \
  --user-name maxc \
  --policy-arn arn:aws:iam::534471514058:policy/aws-mcp-server-policy
```

### Option 2: Attach Inline Policy

If you can't create managed policies, attach an inline policy directly to the user:

```bash
aws iam put-user-policy \
  --user-name maxc \
  --policy-name aws-mcp-server-inline-policy \
  --policy-document file://scripts/iam-policy.json
```

(Note: This requires the user performing this command to have `iam:PutUserPolicy` permission)

## Verification

```bash
# List inline policies
aws iam list-user-policies --user-name maxc

# List attached managed policies
aws iam list-attached-user-policies --user-name maxc

# Test EC2 access
aws ec2 describe-instances --profile maxc --region eu-west-1
```

## Policy Contents

The policy at `scripts/iam-policy.json` grants:

**Read Permissions:**
- `ec2:Describe*` - List EC2 instances, VPCs, subnets, security groups, etc.
- `autoscaling:Describe*` - List Auto Scaling Groups
- `iam:GetRole`, `iam:ListRoles` - List IAM roles
- `s3:ListBucket`, `s3:GetObject` - List and read S3 buckets
- `cloudwatch:*` - CloudWatch metrics and logs
- `logs:*` - CloudWatch logs

**Write Permissions (Region-restricted to eu-west-1):**
- `autoscaling:UpdateAutoScalingGroup`
- `ec2:StartInstances`
- `ec2:StopInstances`
- `ec2:RebootInstances`

## Alternative: Use SSO Profile

Instead of using the `maxc` user, you can authenticate with the `Max` SSO profile which has the Architects role with broader permissions:

```bash
# Login with SSO
aws sso login --profile Max

# Use the Max profile with aws-mcp-server
export AWS_PROFILE=Max
./bin/aws-mcp-server
```

## Next Steps

1. **If you're an admin**: Run the policy attachment commands above
2. **If you're not an admin**: Ask your AWS admin to attach the policy to your user
3. **Once attached**: Test with `aws ec2 describe-instances --profile maxc`
4. **Then run**: `./bin/aws-mcp-server`
