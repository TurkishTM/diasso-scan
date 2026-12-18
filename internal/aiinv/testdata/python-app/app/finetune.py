from openai import OpenAI

client = OpenAI()


def start_finetune(path):
    f = client.files.create(file=open(path, "rb"), purpose="fine-tune")
    return client.fine_tuning.jobs.create(training_file=f.id, model="gpt-4o-mini-2024-07-18")
