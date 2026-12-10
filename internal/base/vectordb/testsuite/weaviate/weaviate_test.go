package weaviate

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/weaviate"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestSuiteVectorDBWeaviate(t *testing.T) {
	// weaviate collection names need to be PascalCase
	collection := createTestCollectionConfig("TestCollection")

	suite.Run(t, testsuite.New(testsuite.Backend{
		Connect: func(t *testing.T) vectordb.IVectorDBConnector {
			require.NoError(t, godotenv.Load(".env"))

			connector, err := weaviate.NewVectorDBConnector(&weaviate.VectorDBConnectorConfig{
				Host:   os.Getenv("HOST"),
				Scheme: os.Getenv("SCHEME"),
			})
			require.NoError(t, err)
			return connector
		},
		CollectionName: collection.Name,
		Collection:     &collection,
		Options: testsuite.Options{
			BatchSize:           10,
			BatchDataCount:      100,
			RandomSparseIndices: true,
			// weaviate normalizes vectors when using COSINE
			NormalizedDenseEmbeddings: true,
		},
	}))
}
