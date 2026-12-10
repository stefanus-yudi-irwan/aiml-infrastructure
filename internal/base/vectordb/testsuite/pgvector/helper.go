package pgvector

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/pgvector"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func createTestCollectionConfig(collection string) pgvector.CollectionConfig {
	return pgvector.CollectionConfig{
		Name: collection,
		DenseEmbeddingFields: []*pgvector.DenseEmbeddingFieldConfig{
			{
				Name:      vectordb.DenseEmbedding1Name,
				Dimension: uint32(testsuite.TEST_DENSE_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.DenseEmbedding2Name,
				Dimension: uint32(testsuite.TEST_DENSE_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
		},
		SparseEmbeddingFields: []*pgvector.SparseEmbeddingFieldConfig{
			{
				Name:      vectordb.SparseEmbedding1Name,
				Dimension: uint32(testsuite.TEST_SPARSE_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.SparseEmbedding2Name,
				Dimension: uint32(testsuite.TEST_SPARSE_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
		},
		DataFields: []*pgvector.DataFieldConfig{
			{
				Name:       vectordb.IDColumnName,
				DataType:   pgvector.DataTypeUUID,
				PrimaryKey: true,
				MaxLength:  64,
			},
			{
				Name:       vectordb.DocumentIDColumnName,
				DataType:   pgvector.DataTypeUUID,
				PrimaryKey: false,
				MaxLength:  64,
			},
			{
				Name:       vectordb.ChunkIDColumnName,
				DataType:   pgvector.DataTypeUUID,
				PrimaryKey: false,
				MaxLength:  64,
			},
			{
				Name:       vectordb.ContentColumnName,
				DataType:   pgvector.DataTypeVarchar,
				PrimaryKey: false,
				MaxLength:  65535,
			},
			{
				Name:       vectordb.MetadataColumnName,
				DataType:   pgvector.DataTypeVarchar,
				PrimaryKey: false,
				MaxLength:  65535,
			},
		},
	}
}

func getEnvInteger(t *testing.T, key string) int {
	value, err := strconv.Atoi(os.Getenv(key))
	require.NoError(t, err, key)
	return value
}

func connectVectorDB(t *testing.T) vectordb.IVectorDBConnector {
	require.NoError(t, godotenv.Load(".env"))

	connector, err := pgvector.NewVectorDBConnector(&pgvector.VectorDBConnectorConfig{
		Host:            os.Getenv("POSTGRES_HOST"),
		Port:            getEnvInteger(t, "POSTGRES_PORT"),
		User:            os.Getenv("POSTGRES_USER"),
		Password:        os.Getenv("POSTGRES_PASSWORD"),
		Database:        os.Getenv("POSTGRES_DATABASE"),
		SSLMode:         os.Getenv("POSTGRES_SSLMODE"),
		MaxConns:        int32(getEnvInteger(t, "POSTGRES_MAX_CONNS")),
		MinConns:        int32(getEnvInteger(t, "POSTGRES_MIN_CONNS")),
		MaxConnLifetime: time.Duration(getEnvInteger(t, "POSTGRES_MAX_CONN_LIFETIME_MINUTE")) * time.Minute,
		MaxConnIdleTime: time.Duration(getEnvInteger(t, "POSTGRES_MAX_CONN_IDLETIME_MINUTE")) * time.Minute,
	})
	require.NoError(t, err)

	return connector
}
