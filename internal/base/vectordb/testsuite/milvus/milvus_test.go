package milvus

import (
	"aiml-infrastructure/internal/base/vectordb/backend/milvus"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type VectorDBTestSuite struct {
	suite.Suite
	VectorDBConnector *milvus.VectorDBConnector
	TestCollection    milvus.CollectionConfig
}

func (v *VectorDBTestSuite) SetupSuite() {
	err := godotenv.Load(".env")
	assert.NoError(v.T(), err)

	milvusConfig := milvus.VectorDBConnectorConfig{
		Address: os.Getenv("CLIENT_ADDRESS"),
	}

	v.VectorDBConnector, err = milvus.NewVectorDBConnector(milvusConfig)
	assert.NoError(v.T(), err)

	v.TestCollection = createTestCollectionConfig("test_collection")
	err = v.TestCollection.Validate()
	assert.NoError(v.T(), err)
}

func (v *VectorDBTestSuite) TearDownSuite() {
	err := v.VectorDBConnector.FlushAll(v.T().Context())
	assert.NoError(v.T(), err)

	err = v.VectorDBConnector.Close(v.T().Context())
	assert.NoError(v.T(), err)
}

func TestSuiteVectorDBMilvus(t *testing.T) {
	suite.Run(t, new(VectorDBTestSuite))
}

func (v *VectorDBTestSuite) Test001ManageCollection() {
	// create test collection inside vector db
	err := v.VectorDBConnector.CreateCollection(v.T().Context(), v.TestCollection)
	assert.NoError(v.T(), err)

	// check if collection exists in vector db
	isExists, err := v.VectorDBConnector.IsCollectionExists(v.T().Context(), v.TestCollection.Name)
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), true, isExists)

	// // delete collection inside vector db
	// err = v.VectorDBConnector.DeleteCollection(v.T().Context(), v.TestCollection.Name)
	// assert.NoError(v.T(), err)

	// // check if collection still exists in vector db
	// isExists, err = v.VectorDBConnector.IsCollectionExists(v.T().Context(), v.TestCollection.Name)
	// assert.NoError(v.T(), err)
	// assert.Equal(v.T(), false, isExists)
}

// func (v *VectorDBTestSuite) Test001ManageCollection() {
// 	err := v.VectorDBConnector.CreateCollection(v.T().Context(), v.TestCollection)
// 	assert.NoError(v.T(), err)

// 	for _, fieldConfig := range configMilvus.Fields {
// 		if fieldConfig.VectorConfig != nil {
// 			err = v.VectorDBConnector.CreateVectorIndex(v.T().Context(), configMilvus.Name, fieldConfig)
// 			assert.NoError(v.T(), err)
// 		}
// 	}

// 	err = v.VectorDBConnector.LoadCollection(v.T().Context(), configMilvus.Name)
// 	assert.NoError(v.T(), err)
// }

// func (v *VectorDBTestSuite) Test002IsCollectionExists() {
// 	collectionName := "test_collection"
// 	exists, err := v.VectorDBConnector.IsCollectionExists(v.T().Context(), collectionName)
// 	assert.NoError(v.T(), err)
// 	assert.True(v.T(), exists)
// }

// func (v *VectorDBTestSuite) Test003Upsert() {
// 	vectorData := createTestVector("test-id-001")
// 	err := v.VectorDBConnector.Upsert(v.T().Context(), "test_collection", vectorData)
// 	assert.NoError(v.T(), err)
// }

// func (v *VectorDBTestSuite) Test004GetByID() {
// 	vectorData := createTestVector("test-id-002")
// 	err := v.VectorDBConnector.Upsert(v.T().Context(), "test_collection", vectorData)
// 	assert.NoError(v.T(), err)

// 	time.Sleep(1 * time.Second)

// 	retrievedData, err := v.VectorDBConnector.GetByID(v.T().Context(), "test_collection", "test-id-002")
// 	assert.NoError(v.T(), err)
// 	assert.Equal(v.T(), vectorData.ID, retrievedData.ID)
// 	assert.Equal(v.T(), vectorData.DocumentID, retrievedData.DocumentID)
// 	assert.Equal(v.T(), vectorData.ChunkID, retrievedData.ChunkID)
// 	assert.Equal(v.T(), vectorData.Content, retrievedData.Content)
// 	assert.Equal(v.T(), vectorData.Embedding, retrievedData.Embedding)
// 	assert.Equal(v.T(), vectorData.Metadata, retrievedData.Metadata)
// }

// func (v *VectorDBTestSuite) Test006Delete() {
// 	collection := "test_collection"
// 	err := v.VectorDBConnector.Delete(v.T().Context(), collection, "test-id-002")
// 	assert.NoError(v.T(), err)
// }

// func (v *VectorDBTestSuite) Test005CountVector() {
// 	collection := "test_collection"
// 	numRecord, err := v.VectorDBConnector.CountVector(v.T().Context(), collection)
// 	assert.NoError(v.T(), err)
// 	assert.Equal(v.T(), int64(2), numRecord)
// }

// func (v *VectorDBTestSuite) Test007DeleteCollection() {
// 	collectionName := "test_collection"
// 	err := v.VectorDBConnector.DeleteCollection(v.T().Context(), collectionName)
// 	assert.NoError(v.T(), err)
// }
