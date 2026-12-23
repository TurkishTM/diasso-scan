import { QdrantClient } from "@qdrant/js-client-rest";

const qdrant = new QdrantClient({ url: "https://abc-123.eu-central.aws.cloud.qdrant.io" });

export async function nearest(queryVector: number[]) {
  return qdrant.search("docs", { vector: queryVector, limit: 5 });
}
