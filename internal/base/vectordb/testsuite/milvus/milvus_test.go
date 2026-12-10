package milvus

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/milvus"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestSuiteVectorDBMilvus(t *testing.T) {
	collection := createTestCollectionConfig("test_collection")
	require.NoError(t, collection.Validate())

	suite.Run(t, testsuite.New(testsuite.Backend{
		Connect: func(t *testing.T) vectordb.IVectorDBConnector {
			require.NoError(t, godotenv.Load(".env"))

			connector, err := milvus.NewVectorDBConnector(&milvus.VectorDBConnectorConfig{
				Address: os.Getenv("CLIENT_ADDRESS"),
			})
			require.NoError(t, err)
			return connector
		},
		CollectionName: collection.Name,
		Collection:     &collection,
		// milvus needs the collection loaded into memory before data operations
		PrepareCollection: func(ctx context.Context, connector vectordb.IVectorDBConnector, name string) error {
			return connector.(*milvus.VectorDBConnector).LoadCollection(ctx, name)
		},
		Options: testsuite.Options{
			BatchSize:       100,
			BatchDataCount:  1000,
			SetSparseLength: true,
		},
	}))
}
