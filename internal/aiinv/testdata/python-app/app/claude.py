import anthropic

client = anthropic.Anthropic()


def draft_reply(conversation_history, account_id):
    with client.messages.stream(
        model="claude-sonnet-4-5",
        max_tokens=1024,
        system="Draft a polite reply.",
        metadata={"user_id": account_id},
        messages=[{"role": "user", "content": conversation_history}],
    ) as stream:
        return stream.get_final_text()
