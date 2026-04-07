package main

import (
	"context"
	"fmt"
	"log"
	"sumanth/my_agent/agent"
)

func main() {
    ctx := context.Background()

    // Set up tools
    toolRegistry := agent.NewToolRegistry()
    toolRegistry.RegisterTool(&agent.CalculatorTool{})
    toolRegistry.RegisterTool(&agent.WebSearchTool{})
    toolRegistry.RegisterTool(&agent.FileReaderTool{})

    // Initialize LLM client (using local Ollama)
    llmClient := agent.NewOllamaClient("http://localhost:11434", "phi3")

    // Create agent
    agentInstance := agent.NewAgent(toolRegistry, llmClient)

    // Run the agent on a task
    task := "Find out what 45 multiplied by 12 is, and then tell me if it's greater than 500"

    log.Println("Starting agent with task:", task)

    result, err := agentInstance.Run(ctx, task)
    if err != nil {
        log.Fatalf("Agent failed: %v", err)
    }

    fmt.Println("Final Result:")
    fmt.Println(result)
}