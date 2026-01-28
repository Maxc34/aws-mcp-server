# scripts/dev.sh
#!/bin/bash
set -e

echo "Starting development environment..."

# Start localstack for AWS service mocking (optional)
if command -v docker >/dev/null 2>&1; then
docker run -d --name localstack -p 4566:4566 localstack/localstack
 echo "✓ LocalStack started for AWS mocking"
fi

# Start the MCP server with live reload
echo "Starting MCP server with live reload..."
air -c .air.toml
# .air.toml
root = "."
tmp_dir = "tmp"

[build]
cmd = "go build -o ./tmp/main ./cmd/server"
bin = "tmp/main"
full_bin = "./tmp/main"
include_ext = ["go", "yaml", "yml", "json"]
exclude_dir = ["assets", "tmp", "vendor", "test"]
include_dir = []
exclude_file = []
log = "build-errors.log"
delay = 1000
stop_on_err = true
send_interrupt = false
kill_delay = 500

[log]
time = false

[color]
main = "magenta"
watcher = "cyan"
build = "yellow"
runner = "green"