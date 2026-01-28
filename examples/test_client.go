package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"
)

type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func main() {
	fmt.Println("Starting MCP server test client...")

	// Start the MCP server with AWS environment variables
	cmd := exec.Command("./bin/aws-mcp-server")
	cmd.Env = append(os.Environ(),
		"AWS_PROFILE=maxc",
		"AWS_REGION=eu-west-1",
	)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Printf("Error creating stdin pipe: %v\n", err)
		return
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Printf("Error creating stdout pipe: %v\n", err)
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		fmt.Printf("Error creating stderr pipe: %v\n", err)
		return
	}

	if err := cmd.Start(); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		return
	}
	fmt.Println("✓ Server started")

	// Read stderr in a goroutine to see any errors
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			fmt.Printf("SERVER STDERR: %s\n", scanner.Text())
		}
	}()

	// Give the server a moment to initialize
	time.Sleep(500 * time.Millisecond)

	// Test initialization
	initReq := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params:  map[string]interface{}{},
	}

	reqData, _ := json.Marshal(initReq)
	fmt.Fprintf(stdin, "%s\n", reqData)
	fmt.Printf("→ Sent initialize request\n")

	// Read response
	scanner := bufio.NewScanner(stdout)
	if scanner.Scan() {
		var resp JSONRPCResponse
		json.Unmarshal(scanner.Bytes(), &resp)
		fmt.Printf("← Initialize response: %+v\n", resp)
	} else {
		fmt.Println("✗ No response from server")
		stdin.Close()
		cmd.Wait()
		return
	}

	// Test resource listing
	listReq := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "resources/list",
	}

	reqData, _ = json.Marshal(listReq)
	fmt.Fprintf(stdin, "%s\n", reqData)
	fmt.Printf("→ Sent resources/list request\n")

	if scanner.Scan() {
		var resp JSONRPCResponse
		json.Unmarshal(scanner.Bytes(), &resp)
		fmt.Printf("← Resources list: %+v\n\n", resp)
	} else {
		fmt.Println("✗ No response from server")
	}

	// Test reading EC2 instances resource (summary)
	readReq := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      3,
		Method:  "resources/read",
		Params: map[string]interface{}{
			"uri": "aws://ec2/instances",
		},
	}

	reqData, _ = json.Marshal(readReq)
	fmt.Fprintf(stdin, "%s\n", reqData)
	fmt.Printf("→ Sent resources/read request for aws://ec2/instances\n")

	var instancesSummary JSONRPCResponse
	if scanner.Scan() {
		json.Unmarshal(scanner.Bytes(), &instancesSummary)
		fmt.Printf("← EC2 Instances Summary:\n")
		respJSON, _ := json.MarshalIndent(instancesSummary.Result, "", "  ")
		fmt.Printf("%s\n\n", respJSON)
	} else {
		fmt.Println("✗ No response from server")
		stdin.Close()
		cmd.Wait()
		return
	}

	// Parse instance data to get individual instance IDs
	if instancesSummary.Result != nil {
		resultMap := instancesSummary.Result.(map[string]interface{})
		if contents, ok := resultMap["contents"].([]interface{}); ok && len(contents) > 0 {
			content := contents[0].(map[string]interface{})
			if textData, ok := content["text"].(string); ok {
				var instancesData map[string]interface{}
				json.Unmarshal([]byte(textData), &instancesData)

				if instances, ok := instancesData["instances"].([]interface{}); ok {
					fmt.Println("========================================")
					fmt.Printf("📋 Fetching detailed information for %d EC2 instance(s)...\n", len(instances))
					fmt.Println("========================================\n")

					for idx, inst := range instances {
						instMap := inst.(map[string]interface{})
						instanceID := instMap["id"].(string)

						// Request detailed information for each instance
						detailReq := JSONRPCRequest{
							JSONRPC: "2.0",
							ID:      4 + idx,
							Method:  "resources/read",
							Params: map[string]interface{}{
								"uri": "aws://ec2/instances/" + instanceID,
							},
						}

						reqData, _ := json.Marshal(detailReq)
						fmt.Fprintf(stdin, "%s\n", reqData)
						fmt.Printf("→ Sent detailed request for instance: %s\n", instanceID)

						if scanner.Scan() {
							var detailResp JSONRPCResponse
							json.Unmarshal(scanner.Bytes(), &detailResp)
							fmt.Printf("← Detailed Data for %s:\n", instanceID)
							respJSON, _ := json.MarshalIndent(detailResp.Result, "", "  ")
							fmt.Printf("%s\n\n", respJSON)
						} else {
							fmt.Printf("✗ No response from server for instance %s\n\n", instanceID)
						}
					}
				}
			}
		}
	}

	stdin.Close()
	cmd.Wait()
	fmt.Println("✓ Test complete")
}
