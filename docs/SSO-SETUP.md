# AWS MCP Server - SSO Authentication Guide

## Overview
The AWS MCP Server can be run with two authentication methods:
1. **IAM User Credentials** (what we're currently using with `maxc`)
2. **AWS SSO** (what you want to use with `Max` profile for Architects role)

## SSO Authentication Setup

### Prerequisites
- AWS CLI v2 installed
- SSO profile configured in `~/.aws/config`
- Browser access for authentication

### Step 1: Authenticate with SSO

Run the authentication command:
```bash
aws sso login --profile Max
```

This will:
1. Open a browser to Payoneer AWS authentication
2. Request a device code if browser doesn't open
3. Create cached credentials in `~/.aws/sso/cache/`

**Device Code URL** (if browser doesn't open):
```
https://payoneer.awsapps.com/start/#/device
```

### Step 2: Verify Authentication

Check that authentication was successful:
```bash
aws sts get-caller-identity --profile Max
```

Expected output:
```json
{
    "UserId": "AIDAXXXXXXXXXX",
    "Account": "534471514058",
    "Arn": "arn:aws:iam::534471514058:role/Architects"
}
```

### Step 3: Run the Server with SSO

#### Option A: Using the provided script
```bash
./scripts/run-with-sso.sh
```

#### Option B: Manual execution
```bash
export AWS_PROFILE=Max
export AWS_REGION=eu-west-1
./bin/aws-mcp-server
```

#### Option C: Set environment before running
```bash
AWS_PROFILE=Max AWS_REGION=eu-west-1 ./bin/aws-mcp-server
```

## Testing with SSO

Once the server is running with SSO credentials:

### Test in a new terminal:
```bash
go run examples/test_client.go
```

### Expected behavior:
1. Server initializes with Architects role permissions
2. EC2 instances are retrieved successfully
3. Full resource data is returned

## Troubleshooting

### SSO Token Expired
If you get: `Token for https://payoneer.awsapps.com/start does not exist`

Solution: Re-authenticate
```bash
aws sso login --profile Max
```

### Region Fallback Issue
If you see: `no default region in credentials profile, falling back to us-east-1`

Solution: Ensure region is set
```bash
export AWS_REGION=eu-west-1
```

### Permission Denied
If you get EC2 permission errors, ensure you're using the Architects role:
```bash
aws sts get-caller-identity --profile Max
```

The ARN should include `role/Architects` not `user/maxc`

## Comparing Authentication Methods

| Feature | IAM User (maxc) | SSO (Max) |
|---------|-----------------|-----------|
| Authentication | Access Keys | Browser/Device Code |
| Permissions | Limited to EC2 | Full Architects role |
| Token Lifetime | Permanent | 12 hours |
| MFA Support | No | Yes |
| Setup | Simple | One-time browser auth |

## Current Status

✅ **Working with IAM User (maxc)**
- Basic credentials: Configured
- EC2 listing: Working
- Region: eu-west-1
- Limitations: No IAM permissions for other services

🔄 **SSO Setup (Max)**
- Profile configured: ✅
- Region configured: ✅
- Browser authentication: Manual step required
- Full permissions: Available once authenticated

## Next Steps

1. Complete SSO authentication (browser step)
2. Run `./scripts/run-with-sso.sh`
3. Verify EC2 instances are retrieved
4. Deploy with full Architects permissions

