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

// func NewVectorDBConnector(config vectordb.VectorDBConnectorConfig) (vectordb.IVectorDBConnector, error) {
// 	if err := config.Validate(); err != nil {
// 		return nil, err
// 	}

// 	switch config.Backend {
// 	case vectordb.BackendMilvus:
// 		c := config.MilvusConfig
// 		return milvus.NewVectorDBConnector(milvus.VectorDBConnectorConfig{
// 			Address:  c.Address,
// 			Username: c.Username,
// 			Password: c.Password,
// 			Db:       c.Db,
// 		})
// 	case vectordb.BackendPGVector:
// 		c := config.PGVectorConfig
// 		return pgvector.NewVectorDBConnector(pgvector.VectorDBConnectorConfig{
// 			Host:            c.Host,
// 			Port:            c.Port,
// 			User:            c.User,
// 			Password:        c.Password,
// 			Database:        c.Database,
// 			SSLMode:         c.SSLMode,
// 			MaxConns:        c.MaxConns,
// 			MinConns:        c.MinConns,
// 			MaxConnLifetime: c.MaxConnLifetime,
// 			MaxConnIdleTime: c.MaxConnIdleTime,
// 		})
// 	case vectordb.BackendQdrant:
// 		c := config.QdrantConfig
// 		return qdrant.NewVectorDBConnector(qdrant.VectorDBConnectorConfig{
// 			Host:   c.Host,
// 			Port:   c.Port,
// 			APIKey: c.APIKey,
// 		})
// 	case vectordb.BackendRedisVectorHash:
// 		c := config.RedisVectorHashConfig
// 		return redisvectorhash.NewVectorDBConnector(redisvectorhash.VectorDBConnectorConfig{
// 			Address:  c.Address,
// 			Username: c.Username,
// 			Password: c.Password,
// 			Db:       c.Db,
// 		})
// 	case vectordb.BackendRedisVectorJSON:
// 		c := config.RedisVectorJSONConfig
// 		return redisvectorjson.NewVectorDBConnector(redisvectorjson.VectorDBConnectorConfig{
// 			Address:  c.Address,
// 			Username: c.Username,
// 			Password: c.Password,
// 			Db:       c.Db,
// 		})
// 	case vectordb.BackendWeaviate:
// 		c := config.WeaviateConfig
// 		return weaviate.NewVectorDBConnector(weaviate.VectorDBConnectorConfig{
// 			Host:   c.Host,
// 			Scheme: c.Scheme,
// 		})
// 	default:
// 		return nil, fmt.Errorf("unsupported vector db backend: %s", config.Backend)
// 	}
// }
