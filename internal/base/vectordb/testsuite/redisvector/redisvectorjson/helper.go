package redisvectorjson

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorjson"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func createTestCollectionConfig(collection string) redisvectorjson.CollectionConfig {
	collectionConfig := redisvectorjson.CollectionConfig{
		Name: collection,
		SparseEmbeddingFields: []*redisvectorjson.SparseEmbeddingFieldConfig{
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.SparseEmbeddingsColumnName,
					vectordb.SparseEmbedding1Name),
			},
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.SparseEmbeddingsColumnName,
					vectordb.SparseEmbedding2Name),
			},
		},
		DenseEmbeddingFields: []*redisvectorjson.DenseEmbeddingFieldConfig{
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.DenseEmbeddingsColumnName,
					vectordb.DenseEmbedding1Name),
				DataType:   redisvectorjson.VECTOR_FLOAT32,
				Dimension:  testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:   redisvectorjson.COSINE,
				Index:      redisvectorjson.HNSW,
				InitialCap: 1000,
				HNSW: &redisvectorjson.HNSWConfig{
					M:              redisvectorjson.HNSW_M_SMALL,
					EFConstruction: redisvectorjson.HNSW_EF_CONSTRUCTION_SMALL,
					EFRuntime:      redisvectorjson.HNSW_EF_RUNTIME_SMALL,
				},
			},
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.DenseEmbeddingsColumnName,
					vectordb.DenseEmbedding2Name),
				DataType:   redisvectorjson.VECTOR_FLOAT32,
				Dimension:  testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:   redisvectorjson.COSINE,
				Index:      redisvectorjson.HNSW,
				InitialCap: 1000,
				HNSW: &redisvectorjson.HNSWConfig{
					M:              redisvectorjson.HNSW_M_SMALL,
					EFConstruction: redisvectorjson.HNSW_EF_CONSTRUCTION_SMALL,
					EFRuntime:      redisvectorjson.HNSW_EF_RUNTIME_SMALL,
				},
			},
		},
		DataFields: []*redisvectorjson.DataFieldConfig{
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.IDColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.DocumentIDColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.ChunkIDColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.ContentColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.person",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.place",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.organization",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.product",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.event",
						vectordb.MetadataColumnName),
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

	config := redisvectorjson.VectorDBConnectorConfig{
		Address:  os.Getenv("CLIENT_ADDRESS"),
		Username: os.Getenv("CLIENT_USERNAME"),
		Password: os.Getenv("CLIENT_PASSWORD"),
		Db:       getEnvInteger(t, "CLIENT_DB"),
	}
	require.NoError(t, config.Validate())

	connector, err := redisvectorjson.NewVectorDBConnector(&config)
	require.NoError(t, err)

	return connector
}
