package factory

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/milvus"
	"aiml-infrastructure/internal/base/vectordb/backend/pgvector"
	"aiml-infrastructure/internal/base/vectordb/backend/qdrant"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorhash"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorjson"
	"aiml-infrastructure/internal/base/vectordb/backend/weaviate"
	"fmt"
)

func NewVectorDBConnectorFactory(config VectorDBConnectorConfig) (vectordb.IVectorDBConnector, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid vector DB config: %w", err)
	}

	switch config.Backend {
	case BackendPGVector:
		return pgvector.NewVectorDBConnector(config.PGVectorConfig)
	case BackendMilvus:
		return milvus.NewVectorDBConnector(config.MilvusConfig)
	case BackendWeaviate:
		return weaviate.NewVectorDBConnector(config.WeaviateConfig)
	case BackendQdrant:
		return qdrant.NewVectorDBConnector(config.QdrantConfig)
	case BackendRedisVectorHash:
		return redisvectorhash.NewVectorDBConnector(config.RedisVectorHashConfig)
	case BackendRedisVectorJSON:
		return redisvectorjson.NewVectorDBConnector(config.RedisVectorJSONConfig)
	default:
		return nil, fmt.Errorf("unsupported vector DB backend: %s", config.Backend)
	}
}
