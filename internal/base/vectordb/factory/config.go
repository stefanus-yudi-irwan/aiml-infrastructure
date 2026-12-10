package factory

import (
	"aiml-infrastructure/internal/base/vectordb/backend/milvus"
	"aiml-infrastructure/internal/base/vectordb/backend/pgvector"
	"aiml-infrastructure/internal/base/vectordb/backend/qdrant"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorhash"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorjson"
	"aiml-infrastructure/internal/base/vectordb/backend/weaviate"
	"errors"
	"fmt"
)

type BackendVectorDB string

const (
	BackendPGVector        BackendVectorDB = "pgvector"
	BackendMilvus          BackendVectorDB = "milvus"
	BackendWeaviate        BackendVectorDB = "weaviate"
	BackendQdrant          BackendVectorDB = "qdrant"
	BackendRedisVectorHash BackendVectorDB = "redis_vector_hash"
	BackendRedisVectorJSON BackendVectorDB = "redis_vector_json"
)

type VectorDBConnectorConfig struct {
	Backend               BackendVectorDB
	PGVectorConfig        *pgvector.VectorDBConnectorConfig
	MilvusConfig          *milvus.VectorDBConnectorConfig
	WeaviateConfig        *weaviate.VectorDBConnectorConfig
	QdrantConfig          *qdrant.VectorDBConnectorConfig
	RedisVectorHashConfig *redisvectorhash.VectorDBConnectorConfig
	RedisVectorJSONConfig *redisvectorjson.VectorDBConnectorConfig
}

func (v *VectorDBConnectorConfig) Validate() error {
	if v.Backend == "" {
		return errors.New("backend cannot be empty")
	}

	switch v.Backend {
	case BackendPGVector:
		if v.PGVectorConfig == nil {
			return errors.New("pgvector config cannot be nil")
		}
		return v.PGVectorConfig.Validate()
	case BackendMilvus:
		if v.MilvusConfig == nil {
			return errors.New("milvus config cannot be nil")
		}
		return v.MilvusConfig.Validate()
	case BackendWeaviate:
		if v.WeaviateConfig == nil {
			return errors.New("weaviate config cannot be nil")
		}
		return v.WeaviateConfig.Validate()
	case BackendQdrant:
		if v.QdrantConfig == nil {
			return errors.New("qdrant config cannot be nil")
		}
		return v.QdrantConfig.Validate()
	case BackendRedisVectorHash:
		if v.RedisVectorHashConfig == nil {
			return errors.New("redis vector hash config cannot be nil")
		}
		return v.RedisVectorHashConfig.Validate()
	case BackendRedisVectorJSON:
		if v.RedisVectorJSONConfig == nil {
			return errors.New("redis vector json config cannot be nil")
		}
		return v.RedisVectorJSONConfig.Validate()
	default:
		return fmt.Errorf("unsupported backend: %s", v.Backend)
	}
}
