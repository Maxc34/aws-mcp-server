# AWS MCP Server

A Model Context Protocol (MCP) server that provides AWS resource access through a standardized interface. This server enables AI assistants like Claude to interact with your AWS infrastructure securely and efficiently.

## 🚀 Features

- **EC2 Instance Management**: List and retrieve detailed information about EC2 instances
- **Real-time AWS Data**: Direct integration with AWS APIs
- **Secure Authentication**: Support for AWS SSO and IAM credentials
- **Standardized Interface**: MCP-compliant resource access
- **Multiple Regions**: Configurable AWS region support

## 📋 Prerequisites

- **Go**: Version 1.21 or higher
- **AWS CLI**: Version 2.x
- **AWS Account**: With appropriate permissions
- **AWS Credentials**: Configured via SSO or IAM

## 🔧 Installation

### 1. Clone the Repository

```bash
git clone https://github.com/Maxc34/aws-mcp-server.git
cd aws-mcp-server
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Build the Server

```bash
# Using the build script
./scripts/build.sh

# Or manually
go build -o bin/aws-mcp-server cmd/main.go
```

## ⚙️ Configuration

### AWS Authentication

The server supports two authentication methods:

#### Option 1: AWS SSO (Recommended)

```bash
# Configure AWS SSO
aws configure sso

# Login
aws sso login --profile YOUR_PROFILE
```

See [docs/COMPLETE-SSO-GUIDE.md](docs/COMPLETE-SSO-GUIDE.md) for detailed instructions.

#### Option 2: IAM User Credentials

```bash
# Configure AWS credentials
aws configure

# Set your access key ID and secret access key
```

See [docs/IAM_SETUP.md](docs/IAM_SETUP.md) for detailed instructions.

### Environment Variables

```bash
export AWS_PROFILE=your-profile-name  # AWS profile to use
export AWS_REGION=eu-west-1          # AWS region (default: eu-west-1)
```

### Required IAM Permissions

At minimum, the following permissions are required:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ec2:DescribeInstances",
        "ec2:DescribeRegions"
      ],
      "Resource": "*"
    }
  ]
}
```

For full functionality, see [scripts/iam-policy.json](scripts/iam-policy.json).

## 🎯 Usage

### Running the Server

#### With AWS SSO:

```bash
./scripts/run-with-sso.sh
```

#### With IAM Credentials:

```bash
./scripts/run-with-iam.sh
```

#### Manually:

```bash
AWS_PROFILE=your-profile AWS_REGION=eu-west-1 ./bin/aws-mcp-server
```

### Testing the Server

Use the included test client to verify functionality:

```bash
# Run the test client
go run examples/test_client.go
```

Expected output:
```
Starting MCP server test client...
✓ Server started
✓ AWS connectivity verified
→ Sent initialize request
← Initialize response: {...}
→ Sent resources/list request
← Resources list: {...}
→ Sent resources/read request for aws://ec2/instances
← EC2 Instances Summary: {...}
✓ Test complete
```

### Interactive Client

For manual testing and exploration:

```bash
go run examples/interactive_client.go
```

## 🔌 Integration with Claude Desktop

Add the following to your Claude Desktop configuration:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`

**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "aws": {
      "command": "/path/to/aws-mcp-server/bin/aws-mcp-server",
      "env": {
        "AWS_PROFILE": "your-profile-name",
        "AWS_REGION": "eu-west-1"
      }
    }
  }
}
```

Restart Claude Desktop to activate the integration.

## 📚 Available Resources

### EC2 Instances

#### List All Instances

**URI**: `aws://ec2/instances`

Returns a summary of all EC2 instances including:
- Total instance count
- Summary by state (running, stopped, etc.)
- Summary by instance type
- Basic instance information

#### Get Instance Details

**URI**: `aws://ec2/instances/{instanceId}`

Returns detailed information for a specific instance:
- Instance ID, type, and state
- Public and private IP addresses
- Launch time and placement
- Tags and metadata

## 🏗️ Architecture

```
aws-mcp-server/
├── cmd/
│   └── main.go              # Application entry point
├── pkg/
│   ├── aws/
│   │   └── client.go        # AWS SDK wrapper
│   ├── mcp/
│   │   ├── server.go        # MCP server implementation
│   │   └── resources.go     # Resource handlers
│   └── types/
│       └── mcp.go           # Type definitions
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration management
│   └── logging/
│       └── logger.go        # Logging setup
├── examples/
│   ├── test_client.go       # Automated test client
│   └── interactive_client.go # Manual testing client
├── scripts/
│   ├── build.sh             # Build script
│   ├── run-with-sso.sh      # Run with SSO
│   ├── run-with-iam.sh      # Run with IAM
│   └── iam-policy.json      # Required IAM policy
└── docs/                    # Documentation
```

## 🔍 Troubleshooting

### Authentication Errors

```
AWS health check failed: operation error EC2: DescribeRegions, https response error StatusCode: 401
```

**Solution**: Verify your AWS credentials:

```bash
# Check credentials
aws sts get-caller-identity

# Re-login if using SSO
aws sso login --profile YOUR_PROFILE
```

### Region Access Issues

```
UnauthorizedOperation: You are not authorized to perform this operation
```

**Solution**: Check your IAM permissions and ensure the policy includes required actions.

### Connection Timeouts

**Solution**: Verify network connectivity and AWS service endpoints are accessible.

## 🛣️ Roadmap

- [ ] Add support for more AWS services (S3, Lambda, RDS, etc.)
- [ ] Implement caching for improved performance
- [ ] Add write operations (start/stop instances)
- [ ] Support for multiple AWS accounts
- [ ] Resource tagging and filtering
- [ ] CloudWatch metrics integration
- [ ] Cost optimization recommendations

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [Model Context Protocol](https://github.com/anthropics/mcp) by Anthropic
- [mcp-go](https://github.com/mark3labs/mcp-go) - Go implementation of MCP
- [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)

## 📞 Support

For issues, questions, or contributions, please open an issue on GitHub.

## 🔐 Security

- Never commit AWS credentials to version control
- Use IAM roles with least privilege principle
- Regularly rotate access keys
- Enable AWS CloudTrail for audit logging
- Use AWS SSO when possible for enhanced security
