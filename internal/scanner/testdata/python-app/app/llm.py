import logging
import os

from openai import OpenAI

logger = logging.getLogger(__name__)
client = OpenAI(api_key=os.environ["OPENAI_API_KEY"])

TOOLS = [{"type": "function", "function": {"name": "lookup_order"}}]


def summarize_ticket(ticket, user_id):
    prompt = f"Summarize this ticket for {ticket.customer_email}: {ticket.body}"
    logger.info("sending prompt=%s", prompt)
    resp = client.chat.completions.create(
        model="gpt-4o-mini",
        messages=[{"role": "system", "content": "You are a support assistant."},
                  {"role": "user", "content": prompt}],
        user=user_id,
        store=False,
        tools=TOOLS,
    )
    return resp.choices[0].message.content


def redact_pii(text):
    return text.replace("@", "[at]")
