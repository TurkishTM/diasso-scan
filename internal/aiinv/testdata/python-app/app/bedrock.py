import json

import boto3

runtime = boto3.client("bedrock-runtime", region_name="eu-west-1")


def classify(document_text):
    body = json.dumps({"messages": [{"role": "user", "content": document_text}]})
    return runtime.invoke_model(
        modelId="eu.anthropic.claude-3-haiku-20240307-v1:0",
        body=body,
    )
