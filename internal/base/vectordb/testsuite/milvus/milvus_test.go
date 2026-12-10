package milvus

import (
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestSuiteVectorDBMilvus(t *testing.T) {
	collection := createTestCollectionConfig("test_collection")
	require.NoError(t, collection.Validate())

	suite.Run(t,
		testsuite.NewVectorDBTestSuite(testsuite.VectorDBBackend{
			Connect:           connectVectorDB,
			CollectionName:    collection.Name,
			Collection:        &collection,
			PrepareCollection: prepareCollection,
			DataGenerator: testsuite.TestDataGenerator{
				BatchSize:                 testsuite.TEST_GENERATOR_DATA_BATCH_SIZE,
				BatchDataCount:            testsuite.TEST_GENERATOR_DATA_TOTAL_COUNT,
				DenseVectorDimension:      testsuite.TEST_DENSE_VECTOR_DIMENSION,
				SparseVectorDimension:     testsuite.TEST_SPARSE_VECTOR_DIMENSION,
				TextContentLength:         testsuite.TEST_TEXT_CONTENT_LENGTH,
				RandomSparseIndices:       false,
				NormalizedDenseEmbeddings: false,
				UnorderedSparseEmbeddings: false,
			},
		},
		),
	)
}
