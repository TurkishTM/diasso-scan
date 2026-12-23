package main

import (
	"bytes"
	"net/http"
)

const vertexURL = "https://europe-west4-aiplatform.googleapis.com/v1/projects/p/locations/europe-west4/publishers/google/models/gemini-2.0-flash:generateContent"

func callVertex(body []byte) (*http.Response, error) {
	return http.Post(vertexURL, "application/json", bytes.NewReader(body))
}
