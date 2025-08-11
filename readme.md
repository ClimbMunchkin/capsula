
# 🥚 Capsula: Automated File Agent for AI Interaction

## 📌 Overview

This service **watches a specified filesystem directory**. When a new file appears, it:

1. **Analyzes its content** for AI queries (e.g., text marked with a specific prefix or formatting).
2. If a query is detected:
   * Sends it to an AI API (e.g., LLM).
   * Writes the AI’s response **back into the same file**, extending its content.
3. Optionally:
   * Creates additional files (e.g., sub-requests, logs, metadata).
4. If the AI’s response **contains clarifying or child queries** (e.g., marked with a special tag), the service:
   * Extracts these sub-queries,
   * Automatically sends them in the next processing cycle,
   * Handles their responses and writes them back as well.

## 🚀 Quick Start

You can run Capsula locally using Docker in just a few steps.

### 🔐 Get an API Key

To use the service, you need an API key from [Together AI](https://together.ai):

1. Register at https://together.ai  
2. Go to your API keys page: https://api.together.ai/settings/api-keys  
3. Copy your key  
4. Pass it via the `API_KEY` environment variable


### 📦 Run via Docker

```bash
docker run --rm \
  --name capsula \
  -v YOUR_WATCHED_DIR:/app/workspace \
  -e TOGETHER_API_KEY=YOUR_SECRET_API_KEY \
  climbmunchkin/capsula:latest
```

Replace YOUR_SECRET_API_KEY with your actual Together AI API key, and YOUR_WATCHED_DIR with the path to your watched directory.
