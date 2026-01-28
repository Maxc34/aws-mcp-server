# AWS MCP Server - Complete SSO Setup Guide

## Current Situation
- AWS CLI is running in background waiting for authentication
- You need to complete browser authentication with device code
- Once authenticated, the server will be ready to use

## Step-by-Step Instructions

### Step 1: Find Your Device Code

**In your current terminal**, look for output similar to:

```
Attempting to open your default browser.
If the browser does not open or you wish to use a different device to authorize this request, open the following URL:

https://payoneer.awsapps.com/start/#/device

Then enter the code:

XXXX-XXXX
```

**Copy the code** (e.g., `XXXX-XXXX`)

### Step 2: Open Browser Authentication URL

On ANY device (desktop, phone, tablet):

**Open this URL:**
```
https://payoneer.awsapps.com/start/#/device
```

### Step 3: Enter Device Code

1. When prompted on the website, enter the code you copied
2. Click "Submit" or "Continue"
3. Sign in with your Payoneer credentials when prompted
4. Click "Confirm and Continue"
5. **IMPORTANT: DO NOT CLOSE THE BROWSER TAB YET**

### Step 4: Wait for Terminal Confirmation

Back in your terminal:
- AWS CLI is polling for the authentication in the background
- It will automatically detect when you complete authentication
- You should see a success message like:
  ```
  Successfully authenticated with SSO!
  ```

### Step 5: Verify Authentication

Once authentication completes, test with:

```bash
aws sts get-caller-identity --profile Max
```

You should see:
```json
{
    "UserId": "...",
    "Account": "534471514058",
    "Arn": "arn:aws:iam::534471514058:role/Architects"
}
```

### Step 6: Run the MCP Server

```bash
AWS_PROFILE=Max ./bin/aws-mcp-server
```

### Step 7: Test in Another Terminal

```bash
cd /Users/maxca/aiops-projects/aws-mcp-server
go run examples/test_client.go
```

## Troubleshooting

### Terminal is Hung/Frozen
- This is normal - AWS CLI is waiting for authentication
- Keep the terminal open
- Complete steps 2-4 in your browser
- Terminal will update automatically

### Device Code Not Showing
Try running manually:
```bash
kill %1 2>/dev/null || true
aws sso login --profile Max
```

Then follow steps 1-4

### "Device Code Expired"
- If more than 15 minutes have passed, codes expire
- Kill the process: `kill %1`
- Run `aws sso login --profile Max` again
- You'll get a new device code

### Authentication Doesn't Detect
1. Check if authenticated manually:
   ```bash
   aws sts get-caller-identity --profile Max
   ```

2. If it works, authentication succeeded even if terminal didn't show it

### Permission Error After Auth
If you get "not authorized to perform ec2:DescribeInstances":
- You authenticated but don't have permissions
- Ask an admin to add policies OR
- Use the `maxc` IAM user instead (already works)

## Quick Reference

| Command | Purpose |
|---------|---------|
| `aws sso login --profile Max` | Start authentication |
| `jobs -l` | Check background job status |
| `fg` | Bring SSO to foreground (Ctrl+C to background again) |
| `aws sts get-caller-identity --profile Max` | Verify credentials |
| `AWS_PROFILE=Max ./bin/aws-mcp-server` | Run server with SSO |
| `go run examples/test_client.go` | Test the server |

## Alternative: Use IAM User (maxc)

If SSO continues to have issues, switch to the working IAM user:

```bash
./bin/aws-mcp-server
```

This works immediately with `maxc` credentials!

