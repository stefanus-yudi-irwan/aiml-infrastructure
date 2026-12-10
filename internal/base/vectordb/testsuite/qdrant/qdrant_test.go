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
	"github.com/stretchr/testify/suite"
)

func TestSuiteVectorDBQdrant(t *testing.T) {
	collection := createTestCollectionConfig("test_collection")

	suite.Run(t, testsuite.New(testsuite.Backend{
		Connect: func(t *testing.T) vectordb.IVectorDBConnector {
			require.NoError(t, godotenv.Load(".env"))

			port, err := strconv.Atoi(os.Getenv("PORT"))
			require.NoError(t, err)

			connector, err := qdrant.NewVectorDBConnector(&qdrant.VectorDBConnectorConfig{
				Host:   os.Getenv("HOST"),
				Port:   port,
				APIKey: os.Getenv("API_KEY"),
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
			// qdrant normalizes vectors when using COSINE
			NormalizedDenseEmbeddings: true,
			// qdrant returns sparse entries sorted by index
			UnorderedSparseEmbeddings: true,
		},
	}))
}
