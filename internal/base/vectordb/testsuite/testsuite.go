package testsuite

import (
	"aiml-infrastructure/internal/base/vectordb"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const (
	TEST_DENSE_VECTOR_DIMENSION     int = 256
	TEST_SPARSE_VECTOR_DIMENSION    int = 128
	TEST_TEXT_CONTENT_LENGTH        int = 1000
	TEST_GENERATOR_DATA_BATCH_SIZE  int = 100
	TEST_GENERATOR_DATA_TOTAL_COUNT int = 1000
)

type VectorDBBackend struct {
	Connect           func(t *testing.T) vectordb.IVectorDBConnector
	CollectionName    string
	Collection        vectordb.ICollectionConfig
	PrepareCollection func(ctx context.Context, connector vectordb.IVectorDBConnector, collection string) error
	DataGenerator     TestDataGenerator
}

type VectorDBTestSuite struct {
	suite.Suite
	backend       VectorDBBackend
	dataGenerator TestDataGenerator
	connector     vectordb.IVectorDBConnector
}

func NewVectorDBTestSuite(backend VectorDBBackend) *VectorDBTestSuite {
	return &VectorDBTestSuite{
		backend:       backend,
		dataGenerator: backend.DataGenerator,
	}
}

func (v *VectorDBTestSuite) SetupSuite() {
	require.NotNil(v.T(), v.backend.Connect, "Backend.Connect is required")
	require.NotNil(v.T(), v.backend.Collection, "Backend.Collection is required")
	require.NotEmpty(v.T(), v.backend.CollectionName, "Backend.CollectionName is required")

	v.connector = v.backend.Connect(v.T())
	require.NotNil(v.T(), v.connector)
}

func (v *VectorDBTestSuite) TearDownSuite() {
	if v.connector == nil {
		return
	}

	err := v.connector.FlushAll(v.T().Context())
	assert.NoError(v.T(), err)

	err = v.connector.Close()
	assert.NoError(v.T(), err)
}

func (v *VectorDBTestSuite) Test001ManageCollection() {
	v.createCollection()

	isExists, err := v.connector.IsCollectionExists(v.T().Context(), v.backend.CollectionName)
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), true, isExists)

	v.deleteCollection()

	isExists, err = v.connector.IsCollectionExists(v.T().Context(), v.backend.CollectionName)
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), false, isExists)
}

func (v *VectorDBTestSuite) Test002ManageSingleData() {
	v.createCollection()

	testDataID := uuid.New().String()
	dataInsert := v.dataGenerator.generateTestData(testDataID)
	assert.NoError(v.T(), dataInsert.Validate())

	err := v.connector.Upsert(v.T().Context(), v.backend.CollectionName, dataInsert)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(1)
	v.assertStoredInCollection(dataInsert, dataInsert, dataInsert, dataInsert)

	err = v.connector.Delete(v.T().Context(), v.backend.CollectionName, testDataID)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(0)
	v.deleteCollection()
}

func (v *VectorDBTestSuite) Test003ManageBatchData() {
	v.createCollection()

	batchNumber := v.backend.DataGenerator.BatchSize
	dataInsertID := generateBulkTestDataID(v.backend.DataGenerator.BatchDataCount)
	dataInsertIDHalf := dataInsertID[:len(dataInsertID)/2]
	dataInsert := v.dataGenerator.generateBulkTestData(dataInsertID)

	for _, data := range dataInsert {
		assert.NoError(v.T(), data.Validate())
	}

	err := v.connector.UpsertBatch(v.T().Context(), v.backend.CollectionName, dataInsert, batchNumber)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(len(dataInsertID))
	for _, data := range dataInsert {
		v.assertStoredInCollection(data, data, data, data)
	}

	err = v.connector.DeleteBatch(v.T().Context(), v.backend.CollectionName, dataInsertIDHalf, batchNumber)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(len(dataInsertID) - len(dataInsertIDHalf))

	err = v.connector.FlushCollection(v.T().Context(), v.backend.CollectionName)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(0)
	v.deleteCollection()
}

func (v *VectorDBTestSuite) Test004ManageSinglePartialData() {
	v.createCollection()

	dataKey := uuid.New().String()
	dataIdentity := v.dataGenerator.generateTestDataIdentity(dataKey)

	dataDense := v.dataGenerator.insertDenseEmbeddings(dataIdentity)
	err := v.connector.Upsert(v.T().Context(), v.backend.CollectionName, dataDense)
	assert.NoError(v.T(), err)

	dataSparse := v.dataGenerator.insertSparseEmbeddings(dataIdentity)
	err = v.connector.Upsert(v.T().Context(), v.backend.CollectionName, dataSparse)
	assert.NoError(v.T(), err)

	dataMetadata := v.dataGenerator.insertMetadata(dataIdentity)
	err = v.connector.Upsert(v.T().Context(), v.backend.CollectionName, dataMetadata)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(1)
	v.assertStoredInCollection(dataIdentity, dataDense, dataSparse, dataMetadata)

	// test delete stored data
	err = v.connector.Delete(v.T().Context(), v.backend.CollectionName, dataKey)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(0)
	v.deleteCollection()
}

func (v *VectorDBTestSuite) Test005ManageBatchPartialData() {
	v.createCollection()

	batchNumber := v.backend.DataGenerator.BatchSize
	dataInsertID := generateBulkTestDataID(v.backend.DataGenerator.BatchDataCount)
	dataInsertIDHalf := dataInsertID[:len(dataInsertID)/2]
	dataIdentity := v.dataGenerator.generateBulkTestDataIdentity(dataInsertID)

	dataDense := v.dataGenerator.insertBulkDenseEmbeddings(dataIdentity)
	err := v.connector.UpsertBatch(v.T().Context(), v.backend.CollectionName, dataDense, batchNumber)
	assert.NoError(v.T(), err)

	dataSparse := v.dataGenerator.insertBulkSparseEmbeddings(dataIdentity)
	err = v.connector.UpsertBatch(v.T().Context(), v.backend.CollectionName, dataSparse, batchNumber)
	assert.NoError(v.T(), err)

	dataMetadata := v.dataGenerator.insertBulkMetadata(dataIdentity)
	err = v.connector.UpsertBatch(v.T().Context(), v.backend.CollectionName, dataMetadata, batchNumber)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(len(dataInsertID))

	for index, data := range dataIdentity {
		v.assertStoredInCollection(data, dataDense[index], dataSparse[index], dataMetadata[index])
	}

	err = v.connector.DeleteBatch(v.T().Context(), v.backend.CollectionName, dataInsertIDHalf, batchNumber)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(len(dataInsertID) - len(dataInsertIDHalf))

	err = v.connector.FlushCollection(v.T().Context(), v.backend.CollectionName)
	assert.NoError(v.T(), err)

	v.assertCountInCollection(0)
	v.deleteCollection()
}

func (v *VectorDBTestSuite) createCollection() {
	err := v.connector.CreateCollection(v.T().Context(), v.backend.Collection)
	assert.NoError(v.T(), err)

	if v.backend.PrepareCollection != nil {
		err = v.backend.PrepareCollection(v.T().Context(), v.connector, v.backend.CollectionName)
		assert.NoError(v.T(), err)
	}
}

func (v *VectorDBTestSuite) deleteCollection() {
	err := v.connector.DeleteCollection(v.T().Context(), v.backend.CollectionName)
	assert.NoError(v.T(), err)
}

func (v *VectorDBTestSuite) assertCountInCollection(expected int) {
	count, err := v.connector.CountVector(v.T().Context(), v.backend.CollectionName)
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), expected, count)
}

func (v *VectorDBTestSuite) assertStoredInCollection(identity, dense, sparse, metadata vectordb.Data) {
	dataGet, err := v.connector.GetByID(v.T().Context(), v.backend.CollectionName, identity.ID)
	assert.NoError(v.T(), err)

	assert.Equal(v.T(), identity.ID, dataGet.ID)
	assert.Equal(v.T(), identity.DocumentID, dataGet.DocumentID)
	assert.Equal(v.T(), identity.ChunkID, dataGet.ChunkID)
	assert.Equal(v.T(), identity.Content, dataGet.Content)

	if v.backend.DataGenerator.UnorderedSparseEmbeddings {
		assert.Equal(v.T(),
			normalizeSparseEmbeddingsMap(sparse.SparseEmbeddings),
			normalizeSparseEmbeddingsMap(dataGet.SparseEmbeddings))
	} else {
		assert.Equal(v.T(), sparse.SparseEmbeddings, dataGet.SparseEmbeddings)
	}

	for key, vector := range dense.DenseEmbeddings {
		if v.backend.DataGenerator.NormalizedDenseEmbeddings {
			vector = vectordb.NormalizeVector(vector)
		}
		cosineSimilarityScore, err := vectordb.CosineSimilarity(vector, dataGet.DenseEmbeddings[key])
		assert.NoError(v.T(), err)
		assert.LessOrEqual(v.T(), float32(0.00001), cosineSimilarityScore)
	}

	assert.Equal(v.T(), metadata.Metadata, dataGet.Metadata)
}
