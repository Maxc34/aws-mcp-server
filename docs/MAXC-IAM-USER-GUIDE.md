# AWS MCP Server - IAM User (maxc) Setup Guide

## Overview
This guide explains how to use the `maxc` IAM user with permanent credentials for the AWS MCP Server. This is the **recommended approach** because:
- ✅ No browser authentication required
- ✅ Permanent credentials (no session timeout)
- ✅ Works immediately
- ✅ No browser issues

## Current Credentials Status

Your `maxc` user credentials are already configured and working:
```
AWS Account: 534471514058
Region: eu-west-1
Access Key: AKIAXY4H4C7FBKIOSCEE
```

## Viewing Your Credentials

Your credentials are stored in: `~/.aws/credentials`

To view them (safely):
```bash
cat ~/.aws/credentials
```

You should see:
```ini
[maxc]
aws_access_key_id = AKIAXY4H4C7FBKIOSCEE
aws_secret_access_key = [your-secret-key]
```

## Verifying Credentials Work

Test your credentials:
```bash
aws sts get-caller-identity --profile maxc
```

Expected output:
```json
{
    "UserId": "AIDAXY4H4C7FBG53KWK67",
    "Account": "534471514058",
    "Arn": "arn:aws:iam::534471514058:user/maxc"
}
```

## Running the Server with maxc

### Option 1: Using Default Profile (Easiest)
```bash
cd /Users/maxca/aiops-projects/aws-mcp-server
./bin/aws-mcp-server
```

The server will automatically use `maxc` credentials if they're in the default profile.

### Option 2: Explicitly Set Profile
```bash
export AWS_PROFILE=maxc
./bin/aws-mcp-server
```

### Option 3: Set in Command
```bash
AWS_PROFILE=maxc ./bin/aws-mcp-server
```

## Testing the Server

Once running, in another terminal:

```bash
cd /Users/maxca/aiops-projects/aws-mcp-server
go run examples/test_client.go
```

Expected output:
```
Starting MCP server test client...
✓ Server started
→ Sent initialize request
← Initialize response: ...
→ Sent resources/list request
← Resources list: ...
→ Sent resources/read request for aws://ec2/instances
← EC2 Instances Data:
{
  "contents": [
    {
      "mimeType": "application/json",
      "text": "{\n \"instances\": [\n  {\n   \"id\": \"i-04832a209b4272442\",\n   \"name\": \"mcp-test\",\n   ...
```

## Setting Up Full Permissions (Optional)

Currently `maxc` has limited permissions. To add full AWS access:

### Step 1: Create Policy Document (Already Done)
Location: `scripts/iam-policy-full.json`

This policy grants access to:
- EC2 (full)
- AutoScaling (full)
- IAM (read-only)
- S3 (full)
- CloudWatch & Logs (full)

### Step 2: Admin Attaches Policy
An administrator needs to run this **one time**:

```bash
# From the project directory
aws iam put-user-policy --user-name maxc \
  --policy-name MCP-Full-Access \
  --policy-document file://scripts/iam-policy-full.json \
  --profile Max
```

OR using your own credentials once configured:

```bash
aws iam put-user-policy --user-name maxc \
  --policy-name MCP-Full-Access \
  --policy-document file://scripts/iam-policy-full.json
```

### Step 3: Verify Permissions
```bash
aws iam list-user-policies --user-name maxc --profile maxc
```

You should see:
```
{
    "PolicyNames": [
        "MCP-Full-Access"
    ]
}
```

## Managing Your Credentials Securely

### ⚠️ Important Security Tips:

1. **Never commit credentials to Git:**
   ```bash
   # Check that credentials file is ignored
   cat .gitignore
   # Should include: ~/.aws/credentials
   ```

2. **Rotate credentials regularly:**
   ```bash
   # If compromised, delete and create new access keys:
   aws iam delete-access-key --access-key-id AKIAXY4H4C7FBKIOSCEE --user-name maxc --profile Max
   aws iam create-access-key --user-name maxc --profile Max
   ```

3. **Use environment variables for sensitive operations:**
   ```bash
   # Instead of putting credentials in code, use env vars:
   export AWS_ACCESS_KEY_ID="your-access-key"
   export AWS_SECRET_ACCESS_KEY="your-secret-key"
   export AWS_REGION="eu-west-1"
   ```

4. **Restrict credential file permissions:**
   ```bash
   chmod 600 ~/.aws/credentials
   chmod 700 ~/.aws/
   ```

## Quick Start Script

Create a script to run the server easily:

```bash
#!/bin/bash
# run-mcp-server.sh

cd /Users/maxca/aiops-projects/aws-mcp-server

echo "Starting AWS MCP Server with maxc credentials..."
echo ""

# Verify credentials first
echo "Verifying AWS credentials..."
aws sts get-caller-identity --profile maxc

if [ $? -ne 0 ]; then
    echo "❌ Failed to verify credentials"
    exit 1
fi

echo "✅ Credentials verified"
echo ""

# Run the server
AWS_PROFILE=maxc ./bin/aws-mcp-server
```

Save as: `scripts/run-with-maxc.sh`

Then run:
```bash
chmod +x scripts/run-with-maxc.sh
./scripts/run-with-maxc.sh
```

## Troubleshooting

### Credential Error: "InvalidClientTokenId"
This means the access key is invalid or expired.

**Solution:**
1. Verify credentials in `~/.aws/credentials`
2. Check with: `aws sts get-caller-identity --profile maxc`
3. If failed, create new access keys (requires admin)

### Permission Denied Errors
The `maxc` user needs the IAM policies attached.

**Solution:**
1. Ask admin to run the IAM policy attachment command (see above)
2. Or use the `Max` SSO profile which has Architects role

### Region Error: "no default region"
The region is not set in configuration.

**Solution:**
```bash
export AWS_REGION=eu-west-1
AWS_PROFILE=maxc ./bin/aws-mcp-server
```

### Server Not Finding Instances
The `maxc` user might not have EC2 permissions yet.

**Solution:**
1. Check current permissions: `aws iam list-user-policies --user-name maxc --profile maxc`
2. Ask admin to attach the EC2 policy
3. Or wait for full permissions to be configured

## Credentials File Format Reference

Location: `~/.aws/credentials`

```ini
[default]
aws_access_key_id = YOUR_ACCESS_KEY
aws_secret_access_key = YOUR_SECRET_KEY

[maxc]
aws_access_key_id = AKIAXY4H4C7FBKIOSCEE
aws_secret_access_key = SKwpDWc50g86R+fYH82rWNox1PsqOkrflqPxEBl1%

[Max]
# SSO profile (not needed for maxc)
# Credentials stored in ~/.aws/sso/cache/
```

And AWS config: `~/.aws/config`

```ini
[default]
region = eu-west-1

[profile maxc]
region = eu-west-1

[profile Max]
sso_start_url = https://payoneer.awsapps.com/start
sso_region = eu-west-1
sso_account_id = 534471514058
sso_role_name = Architects
region = eu-west-1
```

## Environment Variables Alternative

Instead of config files, you can use environment variables:

```bash
export AWS_ACCESS_KEY_ID="AKIAXY4H4C7FBKIOSCEE"
export AWS_SECRET_ACCESS_KEY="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%"
export AWS_DEFAULT_REGION="eu-west-1"

./bin/aws-mcp-server
```

## Comparing Authentication Methods

| Feature | IAM User (maxc) | SSO (Max) |
|---------|-----------------|-----------|
| **Setup Complexity** | Simple | Requires browser |
| **Token Type** | Permanent | 12-hour session |
| **Credentials File** | Yes ✅ | No (cached) |
| **Manual Auth** | No | Yes (browser) |
| **Works Offline** | Yes | Only with valid token |
| **Multi-Factor Auth** | No | Yes (if configured) |
| **Rotation Needed** | Annually | Automatic |
| **Current Status** | ✅ Ready | 🔄 Needs SSO |
| **Recommended** | ✅ YES | For MFA needs |

## Next Steps

1. ✅ Credentials are already configured
2. ✅ Test with: `aws sts get-caller-identity --profile maxc`
3. ✅ Run server: `AWS_PROFILE=maxc ./bin/aws-mcp-server`
4. ✅ Test in another terminal: `go run examples/test_client.go`
5. 🔄 (Optional) Ask admin to add full IAM permissions

## Additional Resources

- AWS Credentials Config: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
- IAM Access Keys: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html
- AWS Security Best Practices: https://docs.aws.amazon.com/security/

