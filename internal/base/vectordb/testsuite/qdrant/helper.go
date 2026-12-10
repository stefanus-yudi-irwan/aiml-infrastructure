package qdrant

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/qdrant"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"os"
	"strconv"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func createTestCollectionConfig(collection string) qdrant.CollectionConfig {
	return qdrant.CollectionConfig{
		Name: collection,
		DenseEmbeddingFields: []*qdrant.DenseEmbeddingFieldConfig{
			{
				Name:      vectordb.DenseEmbedding1Name,
				Dimension: testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:  qdrant.COSINE,
				Index:     qdrant.HNSW,
				HNSW: &qdrant.HNSWConfig{
					M:                 qdrant.HNSW_M_SMALL,
					EFConstruction:    qdrant.HNSW_EF_CONSTRUCTION_SMALL,
					FullScanThreshold: qdrant.HNSW_FULL_SCAN_THRESHOLD_SMALL,
				},
			},
			{
				Name:      vectordb.DenseEmbedding2Name,
				Dimension: testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:  qdrant.COSINE,
				Index:     qdrant.HNSW,
				HNSW: &qdrant.HNSWConfig{
					M:                 qdrant.HNSW_M_SMALL,
					EFConstruction:    qdrant.HNSW_EF_CONSTRUCTION_SMALL,
					FullScanThreshold: qdrant.HNSW_FULL_SCAN_THRESHOLD_SMALL,
				},
			},
		},
		SparseEmbeddingFields: []*qdrant.SparseEmbeddingFieldConfig{
			{
				Name: vectordb.SparseEmbedding1Name,
			},
			{
				Name: vectordb.SparseEmbedding2Name,
			},
		},
		DataFields: []*qdrant.DataFieldConfig{
			{Name: "person", Type: qdrant.DataFieldKeyword},
			{Name: "place", Type: qdrant.DataFieldKeyword},
			{Name: "organization", Type: qdrant.DataFieldKeyword},
			{Name: "product", Type: qdrant.DataFieldKeyword},
			{Name: "event", Type: qdrant.DataFieldKeyword},
			{Name: "title", Type: qdrant.DataFieldText},
			{Name: "tags", Type: qdrant.DataFieldKeyword},
			{Name: "description", Type: qdrant.DataFieldText},
			{Name: "float_data", Type: qdrant.DataFieldFloat},
			{Name: "boolean_data", Type: qdrant.DataFieldBool},
			{Name: "float_array", Type: qdrant.DataFieldFloat},
			{Name: "boolean_array", Type: qdrant.DataFieldBool},
		},
		ShardNumber:            2,
		ReplicationFactor:      2,
		WriteConsistencyFactor: 2,
	}
}

func getEnvInteger(t *testing.T, key string) int {
	value, err := strconv.Atoi(os.Getenv(key))
	require.NoError(t, err, key)
	return value
}

func connectVectorDB(t *testing.T) vectordb.IVectorDBConnector {
	require.NoError(t, godotenv.Load(".env"))

	connector, err := qdrant.NewVectorDBConnector(&qdrant.VectorDBConnectorConfig{
		Host:   os.Getenv("HOST"),
		Port:   getEnvInteger(t, "PORT"),
		APIKey: os.Getenv("API_KEY"),
	})

	require.NoError(t, err)

	return connector
}
