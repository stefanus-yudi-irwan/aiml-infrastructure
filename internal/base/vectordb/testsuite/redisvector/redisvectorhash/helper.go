package redisvector

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorhash"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func createTestCollectionConfig(collection string) redisvectorhash.CollectionConfig {
	collectionConfig := redisvectorhash.CollectionConfig{
		Name: collection,
		SparseEmbeddingFields: []*redisvectorhash.SparseEmbeddingFieldConfig{
			{
				Name: fmt.Sprintf("%s:%s",
					vectordb.SparseEmbeddingsColumnName,
					vectordb.SparseEmbedding1Name),
			},
			{
				Name: fmt.Sprintf("%s:%s",
					vectordb.SparseEmbeddingsColumnName,
					vectordb.SparseEmbedding2Name),
			},
		},
		DenseEmbeddingFields: []*redisvectorhash.DenseEmbeddingFieldConfig{
			{
				Name: fmt.Sprintf("%s:%s",
					vectordb.DenseEmbeddingsColumnName,
					vectordb.DenseEmbedding1Name),
				DataType:   redisvectorhash.VECTOR_FLOAT32,
				Dimension:  testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:   redisvectorhash.COSINE,
				Index:      redisvectorhash.HNSW,
				InitialCap: 1000,
				HNSW: &redisvectorhash.HNSWConfig{
					M:              redisvectorhash.HNSW_M_SMALL,
					EFConstruction: redisvectorhash.HNSW_EF_CONSTRUCTION_SMALL,
					EFRuntime:      redisvectorhash.HNSW_EF_RUNTIME_SMALL,
				},
			},
			{
				Name: fmt.Sprintf("%s:%s",
					vectordb.DenseEmbeddingsColumnName,
					vectordb.DenseEmbedding2Name),
				DataType:   redisvectorhash.VECTOR_FLOAT32,
				Dimension:  testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:   redisvectorhash.COSINE,
				Index:      redisvectorhash.HNSW,
				InitialCap: 1000,
				HNSW: &redisvectorhash.HNSWConfig{
					M:              redisvectorhash.HNSW_M_SMALL,
					EFConstruction: redisvectorhash.HNSW_EF_CONSTRUCTION_SMALL,
					EFRuntime:      redisvectorhash.HNSW_EF_RUNTIME_SMALL,
				},
			},
		},
		DataFields: []*redisvectorhash.DataFieldConfig{
			{
				Type: redisvectorhash.FieldTypeText,
				TextField: &redisvectorhash.TextFieldConfig{
					Name: vectordb.IDColumnName,
				},
			},
			{
				Type: redisvectorhash.FieldTypeText,
				TextField: &redisvectorhash.TextFieldConfig{
					Name: vectordb.DocumentIDColumnName,
				},
			},
			{
				Type: redisvectorhash.FieldTypeText,
				TextField: &redisvectorhash.TextFieldConfig{
					Name: vectordb.ChunkIDColumnName,
				},
			},
			{
				Type: redisvectorhash.FieldTypeText,
				TextField: &redisvectorhash.TextFieldConfig{
					Name: vectordb.ContentColumnName,
				},
			},
			{
				Type: redisvectorhash.FieldTypeTag,
				TagField: &redisvectorhash.TagFieldConfig{
					Name:      "person",
					Separator: ",",
				},
			},
			{
				Type: redisvectorhash.FieldTypeTag,
				TagField: &redisvectorhash.TagFieldConfig{
					Name:      "place",
					Separator: ",",
				},
			},
			{
				Type: redisvectorhash.FieldTypeTag,
				TagField: &redisvectorhash.TagFieldConfig{
					Name:      "organization",
					Separator: ",",
				},
			},
			{
				Type: redisvectorhash.FieldTypeTag,
				TagField: &redisvectorhash.TagFieldConfig{
					Name:      "product",
					Separator: ",",
				},
			},
			{
				Type: redisvectorhash.FieldTypeTag,
				TagField: &redisvectorhash.TagFieldConfig{
					Name:      "event",
					Separator: ",",
				},
			},
		},
	}
	return collectionConfig
}

func getEnvInteger(t *testing.T, key string) int {
	value, err := strconv.Atoi(os.Getenv(key))
	require.NoError(t, err, key)
	return value
}

func connectVectorDB(t *testing.T) vectordb.IVectorDBConnector {
	require.NoError(t, godotenv.Load(".env"))

	config := redisvectorhash.VectorDBConnectorConfig{
		Address:  os.Getenv("CLIENT_ADDRESS"),
		Username: os.Getenv("CLIENT_USERNAME"),
		Password: os.Getenv("CLIENT_PASSWORD"),
		Db:       getEnvInteger(t, "CLIENT_DB"),
	}
	require.NoError(t, config.Validate())

	connector, err := redisvectorhash.NewVectorDBConnector(&config)
	require.NoError(t, err)

	return connector
}
