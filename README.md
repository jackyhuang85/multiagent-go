# Gemini Multi-Agent Orchestrator

An interactive, multi-agent CLI application built with Go, Google Genkit, and the Gemini API. This project features a hierarchical agent architecture capable of managing Gmail operations and executing system commands.

## Architecture

This project follows a **Manager-Specialist** hierarchy:

- **Manager Agent (Orchestrator):** The primary entry point. It receives user input and delegates tasks to specialized sub-agents based on the request.
- **Gmail Agent (Specialist):** A dedicated agent encapsulated as a tool. It handles its own authentication and has its own set of tools for searching, reading, and sending emails.
- **System Agent:** Handles local system operations like running shell scripts.

### Key Features

- **Multi-Hierarchy Delegation:** Clean separation of concerns where the Manager only coordinates and specialized agents execute.
- **Encapsulated Authentication:** The Gmail agent handles OAuth 2.0 and token management internally.
- **Dynamic Skill Loading:** Automatically scans the `agents/` directory for `.md` files to update agent intelligence without code changes.
- **Interactive CLI:** Built with `readline` for a smooth experience including cursor movement and history.
- **Token Usage Tracking:** Real-time monitoring of input, output, and total token usage for every prompt.

## Project Structure

```text
├── main.go               # Initialization and main loop
├── agents/               # Agent definitions
│   ├── manager/          # Manager agent instructions
│   ├── gmail/            # Gmail specialist (auth, tools, agent logic)
│   ├── executor/         # System execution tools
│   └── registry.go       # Central tool registry
├── .env                  # API Keys (gitignored)
├── credentials.json      # Google OAuth credentials (gitignored)
└── token.json            # OAuth token (gitignored)
```

## Setup

### Prerequisites

- Go 1.22 or higher
- A Gemini API Key from [Google AI Studio](https://aistudio.google.com/)
- Google Cloud Project with **Gmail API** enabled and **OAuth 2.0 Client ID** (Desktop App)

### Installation

1. Clone the repository.
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Create a `.env` file from the example:
   ```bash
   cp .env.example .env
   ```
   Add your `GEMINI_API_KEY`.
4. Place your Google Cloud `credentials.json` in the root directory.

### Running the Agent

```bash
go run main.go
```

On the first run, the Gmail agent will prompt you to visit a URL to authorize access. Follow the instructions to generate your `token.json`.

## Usage Examples

- "What are my latest unread emails?"
- "Send an email to myself saying 'Meeting at 5pm'"
- "List the files in my current directory and summarize my last email from Boss."

## License

MIT
