package weaviate

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/weaviate"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"fmt"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func createTestCollectionConfig(collection string) weaviate.CollectionConfig {
	return weaviate.CollectionConfig{
		Name:        collection,
		Description: fmt.Sprintf("test collection for collection %v unit testing", collection),
		DenseEmbeddingFields: []*weaviate.DenseEmbeddingFieldConfig{
			{
				Name:      vectordb.DenseEmbedding1Name,
				Dimension: testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:  weaviate.COSINE,
				Index:     weaviate.HNSW,
				HNSW: &weaviate.HNSWConfig{
					M:              weaviate.HNSW_M_SMALL,
					EFRuntime:      weaviate.HNSW_EF_RUNTIME_SMALL,
					EFConstruction: weaviate.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.DenseEmbedding2Name,
				Dimension: testsuite.TEST_DENSE_VECTOR_DIMENSION,
				Distance:  weaviate.COSINE,
				Index:     weaviate.HNSW,
				HNSW: &weaviate.HNSWConfig{
					M:              weaviate.HNSW_M_SMALL,
					EFRuntime:      weaviate.HNSW_EF_RUNTIME_SMALL,
					EFConstruction: weaviate.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
		},
		SparseEmbeddingFields: []*weaviate.SparseEmbeddingFieldConfig{
			{
				Name:        vectordb.SparseEmbedding1Name,
				Description: fmt.Sprintf("description for %s", vectordb.SparseEmbedding1Name),
				DataType:    weaviate.DataFieldText,
			},
			{
				Name:        vectordb.SparseEmbedding2Name,
				Description: fmt.Sprintf("description for %s", vectordb.SparseEmbedding2Name),
				DataType:    weaviate.DataFieldText,
			},
		},
		DataFields: []*weaviate.DataFieldConfig{
			{
				Name: vectordb.DocumentIDColumnName,
				Description: fmt.Sprintf("description for %s",
					vectordb.DocumentIDColumnName),
				DataType: weaviate.DataFieldText,
			},
			{
				Name: vectordb.ChunkIDColumnName,
				Description: fmt.Sprintf("description for %s",
					vectordb.ChunkIDColumnName),
				DataType: weaviate.DataFieldText,
			},
			{
				Name: vectordb.ContentColumnName,
				Description: fmt.Sprintf("description for %s",
					vectordb.ContentColumnName),
				DataType: weaviate.DataFieldText,
			},
			{
				Name: vectordb.MetadataColumnName,
				Description: fmt.Sprintf("description for %v",
					vectordb.MetadataColumnName),
				DataType: weaviate.DataFieldObject,
				Fields: []weaviate.DataFieldConfig{
					{Name: "person", DataType: weaviate.DataFieldTextArray},
					{Name: "place", DataType: weaviate.DataFieldTextArray},
					{Name: "organization", DataType: weaviate.DataFieldTextArray},
					{Name: "product", DataType: weaviate.DataFieldTextArray},
					{Name: "event", DataType: weaviate.DataFieldTextArray},
					{Name: "title", DataType: weaviate.DataFieldText},
					{Name: "tags", DataType: weaviate.DataFieldTextArray},
					{Name: "description", DataType: weaviate.DataFieldText},
					{Name: "float_data", DataType: weaviate.DataFieldFloat},
					{Name: "float_array", DataType: weaviate.DataFieldFloatArray},
					{Name: "boolean_data", DataType: weaviate.DataFieldBool},
					{Name: "boolean_array", DataType: weaviate.DataFieldBoolArray},
				},
			},
		},
	}
}

func connectVectorDB(t *testing.T) vectordb.IVectorDBConnector {
	require.NoError(t, godotenv.Load(".env"))

	connector, err := weaviate.NewVectorDBConnector(&weaviate.VectorDBConnectorConfig{
		Host:   os.Getenv("HOST"),
		Scheme: os.Getenv("SCHEME"),
	})

	require.NoError(t, err)
	return connector
}
