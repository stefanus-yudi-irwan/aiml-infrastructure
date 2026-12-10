// Package testsuite holds the integration test cases shared by every vector
// DB backend. Each backend folder (testsuite/milvus, testsuite/qdrant, ...)
// only describes how to connect and which collection to use, then runs the
// shared cases with suite.Run(t, testsuite.New(backend)).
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

// Shared by every backend: the collection configs and the generated test data use these.
const (
	// TEST_VECTOR_DIMENSION is the dimension of the dense and sparse embeddings.
	TEST_VECTOR_DIMENSION int = 128
	// TEST_CONTENT_LENGTH is the length of the generated content string.
	TEST_CONTENT_LENGTH int = 3000
)

// Options tunes the shared test cases for one backend.
type Options struct {
	// BatchSize is the batch number passed to UpsertBatch and DeleteBatch.
	BatchSize int
	// BatchDataCount is how many records the batch tests insert; half of them are deleted.
	BatchDataCount int

	// RandomSparseIndices generates random uint32 sparse indices instead of 0..dim-1.
	RandomSparseIndices bool
	// SetSparseLength fills SparseEmbedding.Length with TEST_VECTOR_DIMENSION.
	SetSparseLength bool

	// NormalizedDenseEmbeddings: the backend normalizes dense vectors on write
	// (for example COSINE in qdrant and weaviate), so compare against the normalized input.
	NormalizedDenseEmbeddings bool
	// UnorderedSparseEmbeddings: the backend may return sparse entries in another
	// order, so sort both sides by index before comparing.
	UnorderedSparseEmbeddings bool
}

// Backend describes one vector DB implementation under test.
type Backend struct {
	// Connect builds the connector. It runs in SetupSuite, from the backend's
	// test folder, so it can load that folder's .env.
	Connect func(t *testing.T) vectordb.IVectorDBConnector
	// CollectionName is the name of Collection.
	CollectionName string
	// Collection is the config used to create the test collection.
	Collection vectordb.ICollectionConfig
	// PrepareCollection, if set, runs after the collection is created and before
	// any data is written to it (for example milvus LoadCollection).
	PrepareCollection func(ctx context.Context, connector vectordb.IVectorDBConnector, collection string) error

	Options Options
}

// VectorDBTestSuite runs the same integration test cases against any backend.
type VectorDBTestSuite struct {
	suite.Suite
	backend   Backend
	gen       dataGenerator
	Connector vectordb.IVectorDBConnector
}

// New returns a suite for backend, ready for suite.Run.
func New(backend Backend) *VectorDBTestSuite {
	return &VectorDBTestSuite{
		backend: backend,
		gen:     dataGenerator{opts: backend.Options},
	}
}

func (v *VectorDBTestSuite) SetupSuite() {
	require.NotNil(v.T(), v.backend.Connect, "Backend.Connect is required")
	require.NotNil(v.T(), v.backend.Collection, "Backend.Collection is required")
	require.NotEmpty(v.T(), v.backend.CollectionName, "Backend.CollectionName is required")

	v.Connector = v.backend.Connect(v.T())
	require.NotNil(v.T(), v.Connector)
}

func (v *VectorDBTestSuite) TearDownSuite() {
	if v.Connector == nil {
		return
	}

	err := v.Connector.FlushAll(v.T().Context())
	assert.NoError(v.T(), err)

	err = v.Connector.Close()
	assert.NoError(v.T(), err)
}

func (v *VectorDBTestSuite) collection() string {
	return v.backend.CollectionName
}

// createCollection creates the test collection and runs PrepareCollection.
func (v *VectorDBTestSuite) createCollection() {
	err := v.Connector.CreateCollection(v.T().Context(), v.backend.Collection)
	assert.NoError(v.T(), err)

	if v.backend.PrepareCollection != nil {
		err = v.backend.PrepareCollection(v.T().Context(), v.Connector, v.collection())
		assert.NoError(v.T(), err)
	}
}

func (v *VectorDBTestSuite) deleteCollection() {
	err := v.Connector.DeleteCollection(v.T().Context(), v.collection())
	assert.NoError(v.T(), err)
}

func (v *VectorDBTestSuite) assertCount(expected int) {
	count, err := v.Connector.CountVector(v.T().Context(), v.collection())
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), expected, count)
}

// assertStored checks that the stored record with identity's ID matches the
// identity fields, and the dense, sparse and metadata fields of the given sources.
func (v *VectorDBTestSuite) assertStored(identity, dense, sparse, metadata vectordb.Data) {
	dataGet, err := v.Connector.GetByID(v.T().Context(), v.collection(), identity.ID)
	assert.NoError(v.T(), err)

	assert.Equal(v.T(), identity.ID, dataGet.ID)
	assert.Equal(v.T(), identity.DocumentID, dataGet.DocumentID)
	assert.Equal(v.T(), identity.ChunkID, dataGet.ChunkID)
	assert.Equal(v.T(), identity.Content, dataGet.Content)

	if v.backend.Options.UnorderedSparseEmbeddings {
		assert.Equal(v.T(),
			normalizeSparseEmbeddingsMap(sparse.SparseEmbeddings),
			normalizeSparseEmbeddingsMap(dataGet.SparseEmbeddings))
	} else {
		assert.Equal(v.T(), sparse.SparseEmbeddings, dataGet.SparseEmbeddings)
	}

	for key, vector := range dense.DenseEmbeddings {
		if v.backend.Options.NormalizedDenseEmbeddings {
			vector = vectordb.NormalizeVector(vector)
		}
		cosineSimilarityScore, err := vectordb.CosineSimilarity(vector, dataGet.DenseEmbeddings[key])
		assert.NoError(v.T(), err)
		assert.LessOrEqual(v.T(), float32(0.00001), cosineSimilarityScore)
	}

	assert.Equal(v.T(), metadata.Metadata, dataGet.Metadata)
}

func (v *VectorDBTestSuite) Test001ManageCollection() {
	// create test collection inside vector db
	err := v.Connector.CreateCollection(v.T().Context(), v.backend.Collection)
	assert.NoError(v.T(), err)

	// check if collection exists in vector db
	isExists, err := v.Connector.IsCollectionExists(v.T().Context(), v.collection())
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), true, isExists)

	// delete collection inside vector db
	v.deleteCollection()

	// check if collection still exists in vector db
	isExists, err = v.Connector.IsCollectionExists(v.T().Context(), v.collection())
	assert.NoError(v.T(), err)
	assert.Equal(v.T(), false, isExists)
}

func (v *VectorDBTestSuite) Test002ManageSingleData() {
	v.createCollection()

	// create and validate mock test data
	testDataID := uuid.New().String()
	dataInsert := v.gen.generateTestData(testDataID)
	assert.NoError(v.T(), dataInsert.Validate())

	// insert test data into vector db
	err := v.Connector.Upsert(v.T().Context(), v.collection(), dataInsert)
	assert.NoError(v.T(), err)

	// check if test data is inside vector db
	v.assertCount(1)
	v.assertStored(dataInsert, dataInsert, dataInsert, dataInsert)

	// test delete stored data
	err = v.Connector.Delete(v.T().Context(), v.collection(), testDataID)
	assert.NoError(v.T(), err)

	// check if collection is already empty
	v.assertCount(0)

	v.deleteCollection()
}

func (v *VectorDBTestSuite) Test003ManageBatchData() {
	v.createCollection()

	// create and validate bulk mock test data
	batchNumber := v.backend.Options.BatchSize
	dataInsertID := generateBulkTestDataID(v.backend.Options.BatchDataCount)
	dataInsertIDHalf := dataInsertID[:len(dataInsertID)/2]
	dataInsert := v.gen.generateBulkTestData(dataInsertID)

	for _, data := range dataInsert {
		assert.NoError(v.T(), data.Validate())
	}

	// insert test data into vector db
	err := v.Connector.UpsertBatch(v.T().Context(), v.collection(), dataInsert, batchNumber)
	assert.NoError(v.T(), err)

	// check if test data is inside vector db
	v.assertCount(len(dataInsertID))

	// check if all stored test data comply with input data
	for _, data := range dataInsert {
		v.assertStored(data, data, data, data)
	}

	// delete half of the keys in batch
	err = v.Connector.DeleteBatch(v.T().Context(), v.collection(), dataInsertIDHalf, batchNumber)
	assert.NoError(v.T(), err)
	v.assertCount(len(dataInsertID) - len(dataInsertIDHalf))

	// test delete all stored data
	err = v.Connector.FlushCollection(v.T().Context(), v.collection())
	assert.NoError(v.T(), err)
	v.assertCount(0)

	v.deleteCollection()
}

func (v *VectorDBTestSuite) Test004ManageSinglePartialData() {
	v.createCollection()

	dataKey := uuid.New().String()
	dataIdentity := v.gen.generateTestDataIdentity(dataKey)

	// insert test data with dense embedding only into vector db
	dataDense := v.gen.insertDenseEmbeddings(dataIdentity)
	err := v.Connector.Upsert(v.T().Context(), v.collection(), dataDense)
	assert.NoError(v.T(), err)

	// insert test data with sparse embedding only into vector db
	dataSparse := v.gen.insertSparseEmbeddings(dataIdentity)
	err = v.Connector.Upsert(v.T().Context(), v.collection(), dataSparse)
	assert.NoError(v.T(), err)

	// insert test data with metadata only into vector db
	dataMetadata := v.gen.insertMetadata(dataIdentity)
	err = v.Connector.Upsert(v.T().Context(), v.collection(), dataMetadata)
	assert.NoError(v.T(), err)

	// check if the partial upserts were merged into one record
	v.assertCount(1)
	v.assertStored(dataIdentity, dataDense, dataSparse, dataMetadata)

	// test delete stored data
	err = v.Connector.Delete(v.T().Context(), v.collection(), dataKey)
	assert.NoError(v.T(), err)
	v.assertCount(0)

	v.deleteCollection()
}

func (v *VectorDBTestSuite) Test005ManageBatchPartialData() {
	v.createCollection()

	// create bulk mock test data
	batchNumber := v.backend.Options.BatchSize
	dataInsertID := generateBulkTestDataID(v.backend.Options.BatchDataCount)
	dataInsertIDHalf := dataInsertID[:len(dataInsertID)/2]
	dataIdentity := v.gen.generateBulkTestDataIdentity(dataInsertID)

	// insert test data with dense embedding only into vector db
	dataDense := v.gen.insertBulkDenseEmbeddings(dataIdentity)
	err := v.Connector.UpsertBatch(v.T().Context(), v.collection(), dataDense, batchNumber)
	assert.NoError(v.T(), err)

	// insert test data with sparse embedding only into vector db
	dataSparse := v.gen.insertBulkSparseEmbeddings(dataIdentity)
	err = v.Connector.UpsertBatch(v.T().Context(), v.collection(), dataSparse, batchNumber)
	assert.NoError(v.T(), err)

	// insert test data with metadata only into vector db
	dataMetadata := v.gen.insertBulkMetadata(dataIdentity)
	err = v.Connector.UpsertBatch(v.T().Context(), v.collection(), dataMetadata, batchNumber)
	assert.NoError(v.T(), err)

	// check if the partial upserts were merged into one record each
	v.assertCount(len(dataInsertID))

	for index, data := range dataIdentity {
		v.assertStored(data, dataDense[index], dataSparse[index], dataMetadata[index])
	}

	// delete half of the keys in batch
	err = v.Connector.DeleteBatch(v.T().Context(), v.collection(), dataInsertIDHalf, batchNumber)
	assert.NoError(v.T(), err)
	v.assertCount(len(dataInsertID) - len(dataInsertIDHalf))

	// test delete all stored data
	err = v.Connector.FlushCollection(v.T().Context(), v.collection())
	assert.NoError(v.T(), err)
	v.assertCount(0)

	v.deleteCollection()
}
