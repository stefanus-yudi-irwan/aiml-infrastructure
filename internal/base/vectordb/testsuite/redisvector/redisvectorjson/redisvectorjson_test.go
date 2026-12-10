package redisvectorjson

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorjson"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"os"
	"strconv"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestSuiteVectorDBRedisVectorJSON(t *testing.T) {
	collection := createTestCollectionConfig("test_collection")

	suite.Run(t, testsuite.New(testsuite.Backend{
		Connect: func(t *testing.T) vectordb.IVectorDBConnector {
			require.NoError(t, godotenv.Load(".env"))

			clientDB, err := strconv.Atoi(os.Getenv("CLIENT_DB"))
			require.NoError(t, err)

			config := redisvectorjson.VectorDBConnectorConfig{
				Address:  os.Getenv("CLIENT_ADDRESS"),
				Username: os.Getenv("CLIENT_USERNAME"),
				Password: os.Getenv("CLIENT_PASSWORD"),
				Db:       clientDB,
			}
			require.NoError(t, config.Validate())

			connector, err := redisvectorjson.NewVectorDBConnector(&config)
			require.NoError(t, err)
			return connector
		},
		CollectionName: collection.Name,
		Collection:     &collection,
		Options: testsuite.Options{
			BatchSize:           10,
			BatchDataCount:      100,
			RandomSparseIndices: true,
		},
	}))
}
