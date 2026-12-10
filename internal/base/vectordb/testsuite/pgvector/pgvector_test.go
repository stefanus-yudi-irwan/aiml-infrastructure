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
	"github.com/stretchr/testify/suite"
)

func envInt(t *testing.T, key string) int {
	value, err := strconv.Atoi(os.Getenv(key))
	require.NoError(t, err, key)
	return value
}

func TestSuiteVectorDBPGVector(t *testing.T) {
	collection := createTestCollectionConfig("test_schema.test_collection")

	suite.Run(t, testsuite.New(testsuite.Backend{
		Connect: func(t *testing.T) vectordb.IVectorDBConnector {
			require.NoError(t, godotenv.Load(".env"))

			connector, err := pgvector.NewVectorDBConnector(&pgvector.VectorDBConnectorConfig{
				Host:            os.Getenv("POSTGRES_HOST"),
				Port:            envInt(t, "POSTGRES_PORT"),
				User:            os.Getenv("POSTGRES_USER"),
				Password:        os.Getenv("POSTGRES_PASSWORD"),
				Database:        os.Getenv("POSTGRES_DATABASE"),
				SSLMode:         os.Getenv("POSTGRES_SSLMODE"),
				MaxConns:        int32(envInt(t, "POSTGRES_MAX_CONNS")),
				MinConns:        int32(envInt(t, "POSTGRES_MIN_CONNS")),
				MaxConnLifetime: time.Duration(envInt(t, "POSTGRES_MAX_CONN_LIFETIME_MINUTE")) * time.Minute,
				MaxConnIdleTime: time.Duration(envInt(t, "POSTGRES_MAX_CONN_IDLETIME_MINUTE")) * time.Minute,
			})
			require.NoError(t, err)
			return connector
		},
		CollectionName: collection.Name,
		Collection:     &collection,
		Options: testsuite.Options{
			BatchSize:       100,
			BatchDataCount:  1000,
			SetSparseLength: true,
		},
	}))
}
