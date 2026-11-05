package pgvector

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/pgvector"
	"math/rand/v2"

	"github.com/google/uuid"
)

var (
	TEST_VECTOR_DIMENSION int = 100
	TEST_CONTENT_LENGTH   int = 3000
)

func createTestCollectionConfig(collection string) pgvector.CollectionConfig {
	return pgvector.CollectionConfig{
		CollectionName: collection,
		DenseEmbeddingFields: []*pgvector.DenseEmbeddingFieldConfig{
			{
				Name:      vectordb.DenseEmbedding1Name,
				Dimension: uint32(TEST_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.DenseEmbedding2Name,
				Dimension: uint32(TEST_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
		},
		SparseEmbeddingFields: []*pgvector.SparseEmbeddingFieldConfig{
			{
				Name:      vectordb.SparseEmbedding1Name,
				Dimension: uint32(TEST_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.SparseEmbedding2Name,
				Dimension: uint32(TEST_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
		},
		DataFields: []*pgvector.DataFieldConfig{
			{
				Name:       vectordb.IDColumnName,
				DataType:   vectordb.DataTypeUUID,
				PrimaryKey: true,
				MaxLength:  64,
			},
			{
				Name:       vectordb.DocumentIDColumnName,
				DataType:   vectordb.DataTypeUUID,
				PrimaryKey: false,
				MaxLength:  64,
			},
			{
				Name:       vectordb.ChunkIDColumnName,
				DataType:   vectordb.DataTypeUUID,
				PrimaryKey: false,
				MaxLength:  64,
			},
			{
				Name:       vectordb.ContentColumnName,
				DataType:   vectordb.DataTypeVarchar,
				PrimaryKey: false,
				MaxLength:  65535,
			},
			{
				Name:       vectordb.MetadataColumnName,
				DataType:   vectordb.DataTypeVarchar,
				PrimaryKey: false,
				MaxLength:  65535,
			},
		},
	}
}

func generateTestData(id string) vectordb.Data {

	denseEmbeddings := make(map[vectordb.DenseEmbeddingName][]float32)
	sparseEmbeddings := make(map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding)

	denseEmbeddings[vectordb.DenseEmbedding1Name] = generateRandomVector(TEST_VECTOR_DIMENSION)
	denseEmbeddings[vectordb.DenseEmbedding2Name] = generateRandomVector(TEST_VECTOR_DIMENSION)
	sparseEmbeddings[vectordb.SparseEmbedding1Name] = vectordb.SparseEmbedding{
		Indices: generateRandomIndices(TEST_VECTOR_DIMENSION),
		Values:  generateRandomVector(TEST_VECTOR_DIMENSION),
		Length:  uint32(TEST_VECTOR_DIMENSION),
	}
	sparseEmbeddings[vectordb.SparseEmbedding2Name] = vectordb.SparseEmbedding{
		Indices: generateRandomIndices(TEST_VECTOR_DIMENSION),
		Values:  generateRandomVector(TEST_VECTOR_DIMENSION),
		Length:  uint32(TEST_VECTOR_DIMENSION),
	}

	return vectordb.Data{
		ID:               id,
		DocumentID:       uuid.New().String(),
		ChunkID:          uuid.New().String(),
		Content:          generateRandomString(TEST_CONTENT_LENGTH),
		DenseEmbeddings:  denseEmbeddings,
		SparseEmbeddings: sparseEmbeddings,
		Metadata: map[string]interface{}{
			"person":        []string{"personA", "personB", "personC"},
			"place":         []string{"placeA", "placeB", "placeC"},
			"organization":  []string{"orgA", "orgB", "orgC"},
			"product":       []string{"productA", "productB", "productC"},
			"event":         []string{"eventA", "eventB", "eventC"},
			"title":         "titleA",
			"tags":          []string{"tagsA", "tagsB", "tagsC"},
			"description":   "descriptionA",
			"float_data":    1234.567,
			"boolean_data":  true,
			"float_array":   []float64{1.0, 2.0, 3.0, 4.0, 5.0},
			"boolean_array": []bool{true, true, true, false, false},
		},
	}
}

func generateTestDataIdentity(id string) vectordb.Data {
	return vectordb.Data{
		ID:         id,
		DocumentID: uuid.New().String(),
		ChunkID:    uuid.New().String(),
		Content:    generateRandomString(TEST_CONTENT_LENGTH),
	}
}

func insertDenseEmbeddings(data vectordb.Data) vectordb.Data {
	denseEmbeddings := make(map[vectordb.DenseEmbeddingName][]float32)
	denseEmbeddings[vectordb.DenseEmbedding1Name] = generateRandomVector(TEST_VECTOR_DIMENSION)
	denseEmbeddings[vectordb.DenseEmbedding2Name] = generateRandomVector(TEST_VECTOR_DIMENSION)

	return vectordb.Data{
		ID:              data.ID,
		DocumentID:      data.DocumentID,
		ChunkID:         data.ChunkID,
		Content:         data.Content,
		DenseEmbeddings: denseEmbeddings,
	}
}

func insertSparseEmbeddings(data vectordb.Data) vectordb.Data {
	sparseEmbeddings := make(map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding)

	sparseEmbeddings[vectordb.SparseEmbedding1Name] = vectordb.SparseEmbedding{
		Indices: generateRandomIndices(TEST_VECTOR_DIMENSION),
		Values:  generateRandomVector(TEST_VECTOR_DIMENSION),
		Length:  uint32(TEST_VECTOR_DIMENSION),
	}
	sparseEmbeddings[vectordb.SparseEmbedding2Name] = vectordb.SparseEmbedding{
		Indices: generateRandomIndices(TEST_VECTOR_DIMENSION),
		Values:  generateRandomVector(TEST_VECTOR_DIMENSION),
		Length:  uint32(TEST_VECTOR_DIMENSION),
	}

	return vectordb.Data{
		ID:               data.ID,
		DocumentID:       data.DocumentID,
		ChunkID:          data.ChunkID,
		Content:          data.Content,
		SparseEmbeddings: sparseEmbeddings,
	}
}

func insertMetadata(data vectordb.Data) vectordb.Data {
	return vectordb.Data{
		ID:         data.ID,
		DocumentID: data.DocumentID,
		ChunkID:    data.ChunkID,
		Content:    data.Content,
		Metadata: map[string]interface{}{
			"person":        []string{"personA", "personB", "personC"},
			"place":         []string{"placeA", "placeB", "placeC"},
			"organization":  []string{"orgA", "orgB", "orgC"},
			"product":       []string{"productA", "productB", "productC"},
			"event":         []string{"eventA", "eventB", "eventC"},
			"title":         "titleA",
			"tags":          []string{"tagsA", "tagsB", "tagsC"},
			"description":   "descriptionA",
			"float_data":    1234.567,
			"boolean_data":  true,
			"float_array":   []float64{1.0, 2.0, 3.0, 4.0, 5.0},
			"boolean_array": []bool{true, true, true, false, false},
		},
	}
}

func generateBulkTestData(dataID []string) []vectordb.Data {

	bulkData := make([]vectordb.Data, len(dataID))

	for index, id := range dataID {
		bulkData[index] = generateTestData(id)
	}

	return bulkData
}

func generateBulkTestDataIdentity(dataID []string) []vectordb.Data {
	bulkData := make([]vectordb.Data, len(dataID))

	for index, id := range dataID {
		bulkData[index] = generateTestDataIdentity(id)
	}

	return bulkData
}

func insertBulkDenseEmbeddings(arrayData []vectordb.Data) []vectordb.Data {
	bulkData := make([]vectordb.Data, len(arrayData))

	for index, data := range arrayData {
		bulkData[index] = insertDenseEmbeddings(data)
	}

	return bulkData
}

func insertBulkSparseEmbeddings(arrayData []vectordb.Data) []vectordb.Data {
	bulkData := make([]vectordb.Data, len(arrayData))

	for index, data := range arrayData {
		bulkData[index] = insertSparseEmbeddings(data)
	}

	return bulkData
}

func insertBulkMetadata(arrayData []vectordb.Data) []vectordb.Data {
	bulkData := make([]vectordb.Data, len(arrayData))

	for index, data := range arrayData {
		bulkData[index] = insertMetadata(data)
	}

	return bulkData
}

func generateBulkTestDataID(dataCount int) []string {
	bulkDataID := make([]string, dataCount)

	for index := 0; index < dataCount; index++ {
		bulkDataID[index] = uuid.New().String()
	}

	return bulkDataID
}

func generateRandomVector(dim int) []float32 {
	vector := make([]float32, dim)

	for i := range vector {
		vector[i] = rand.Float32()
	}

	return vector
}

func generateRandomIndices(dim int) []uint32 {
	indices := make([]uint32, dim)

	for i := 0; i < dim; i++ {
		indices[i] = uint32(i)
	}

	return indices
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)

	for i := range result {
		result[i] = charset[rand.IntN(len(charset))]
	}

	return string(result)
}
