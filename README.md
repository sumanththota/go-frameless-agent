# go-bare-agent

A minimal AI agent built from scratch in Go — no frameworks, just a tool registry and an Ollama LLM backend.

## How it works

The agent runs a loop: it sends a task to the LLM, parses the response for a tool call, executes the tool, and feeds the result back — until the LLM returns a final answer.

## Tools

| Tool | Description |
|------|-------------|
| `calculator` | Basic arithmetic (`45 * 12`) |
| `web_search` | Web search (stub) |
| `file_reader` | File reading (stub) |

## Prerequisites

- [Ollama](https://ollama.com) running locally on `http://localhost:11434`
- `phi3` model pulled: `ollama pull phi3`

## Run

```bash
go run main.go
```

## Project structure

```
.
├── main.go
└── agent/
    ├── agent.go        # Agent loop and prompt building
    ├── client.go       # Ollama LLM client
    ├── toolRegistry.go # Tool registration and lookup
    └── tools.go        # Tool implementations
```
