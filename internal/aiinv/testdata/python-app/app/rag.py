from openai import OpenAI
from pinecone import Pinecone

oai = OpenAI()
pc = Pinecone()
index = pc.Index("kb")


def embed_and_store(doc_id, chunk_text, tenant_id):
    vec = oai.embeddings.create(model="text-embedding-3-small", input=chunk_text)
    index.upsert(vectors=[(doc_id, vec.data[0].embedding)], namespace=tenant_id)


def search(query_vector):
    return index.query(vector=query_vector, top_k=5)
