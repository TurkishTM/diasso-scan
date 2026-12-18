package main

import "os"

var azureEndpoint = "https://contoso-eu.openai.azure.com/openai/deployments/gpt-4o/chat/completions"
var azureKey = os.Getenv("AZURE_OPENAI_API_KEY")

// Local dev model, not a subprocessor.
var localLLM = "http://localhost:11434/v1"
