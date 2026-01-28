# AWS SSO Authentication - Manual Device Code Flow

## Problem
Browser authentication hangs after clicking "Confirm and Continue"

## Solution: Use Device Code Flow

### Step 1: Start AWS SSO Login
Run in terminal:
```bash
aws sso login --profile Max
```

You'll see output like:
```
Attempting to open your default browser.
If the browser does not open or you wish to use a different device to authorize this request, open the following URL:

https://payoneer.awsapps.com/start/#/device

Then enter the code:

CZLK-PFRD
```

### Step 2: Open Device URL in Browser
**On ANY device** (desktop, laptop, phone, tablet), open:
```
https://payoneer.awsapps.com/start/#/device
```

### Step 3: Enter Device Code
Copy and paste the code shown in terminal. In this example:
```
CZLK-PFRD
```

### Step 4: Complete Authentication
- Sign in with your Payoneer credentials
- **DO NOT close the terminal window**
- The AWS CLI will detect the authentication in the background

### Step 5: Verify Success
Once authenticated, you should see:
```
The following AWS CLI profiles have been configured:
  - Max
```

Or check with:
```bash
aws sts get-caller-identity --profile Max
```

## If Terminal Still Hangs

Sometimes the terminal doesn't automatically detect the authentication. Try:

1. **Keep terminal open** - The AWS CLI is still polling for authentication
2. **Check another terminal** - Open a new terminal and run:
   ```bash
   aws sts get-caller-identity --profile Max
   ```

3. **If successful** - Credentials are cached, you can use them

## Testing After Authentication

Once authenticated (whether terminal detected it or not):

```bash
# Test credentials
aws sts get-caller-identity --profile Max

# Run MCP server
AWS_PROFILE=Max ./bin/aws-mcp-server

# In another terminal, test:
go run examples/test_client.go
```

## Troubleshooting

### Device Code Expired
If code expires (usually after ~15 minutes):
- Run `aws sso login --profile Max` again
- You'll get a new device code
- Repeat steps 2-4

### Browser Shows "Device Code Invalid"
- Make sure you copied the code correctly
- Try a fresh code by restarting SSO login

### Credentials Not Recognized After Authentication
- Clear SSO cache: `rm -rf ~/.aws/sso/cache/*`
- Run `aws sso login --profile Max` again
- Complete authentication

### Multiple Device Codes Shown
- Only use the **most recent** code shown in your terminal
- Ignore any previous codes

## Quick Reference

| What | Command |
|------|---------|
| Start SSO | `aws sso login --profile Max` |
| Check status | `aws sts get-caller-identity --profile Max` |
| Clear cache | `rm -rf ~/.aws/sso/cache/*` |
| Run server | `AWS_PROFILE=Max ./bin/aws-mcp-server` |

