package testsuite

import (
	"aiml-infrastructure/internal/base/vectordb"
	"math/rand/v2"
	"sort"

	"github.com/google/uuid"
)

// dataGenerator builds mock vectordb.Data according to the backend Options.
type dataGenerator struct {
	opts Options
}

func (g dataGenerator) denseEmbeddings() map[vectordb.DenseEmbeddingName][]float32 {
	return map[vectordb.DenseEmbeddingName][]float32{
		vectordb.DenseEmbedding1Name: generateRandomVector(TEST_VECTOR_DIMENSION),
		vectordb.DenseEmbedding2Name: generateRandomVector(TEST_VECTOR_DIMENSION),
	}
}

func (g dataGenerator) sparseEmbedding() vectordb.SparseEmbedding {
	embedding := vectordb.SparseEmbedding{
		Values: generateRandomVector(TEST_VECTOR_DIMENSION),
	}

	if g.opts.RandomSparseIndices {
		embedding.Indices = generateRandomIndices(TEST_VECTOR_DIMENSION)
	} else {
		embedding.Indices = generateSequentialIndices(TEST_VECTOR_DIMENSION)
	}

	if g.opts.SetSparseLength {
		embedding.Length = uint32(TEST_VECTOR_DIMENSION)
	}

	return embedding
}

func (g dataGenerator) sparseEmbeddings() map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding {
	return map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding{
		vectordb.SparseEmbedding1Name: g.sparseEmbedding(),
		vectordb.SparseEmbedding2Name: g.sparseEmbedding(),
	}
}

func testMetadata() map[string]interface{} {
	return map[string]interface{}{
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
	}
}

// identity returns only the identity fields (ID, DocumentID, ChunkID, Content) of data.
func identity(data vectordb.Data) vectordb.Data {
	return vectordb.Data{
		ID:         data.ID,
		DocumentID: data.DocumentID,
		ChunkID:    data.ChunkID,
		Content:    data.Content,
	}
}

func (g dataGenerator) generateTestData(id string) vectordb.Data {
	data := g.generateTestDataIdentity(id)
	data.DenseEmbeddings = g.denseEmbeddings()
	data.SparseEmbeddings = g.sparseEmbeddings()
	data.Metadata = testMetadata()
	return data
}

func (g dataGenerator) generateTestDataIdentity(id string) vectordb.Data {
	return vectordb.Data{
		ID:         id,
		DocumentID: uuid.New().String(),
		ChunkID:    uuid.New().String(),
		Content:    generateRandomString(TEST_CONTENT_LENGTH),
	}
}

func (g dataGenerator) insertDenseEmbeddings(data vectordb.Data) vectordb.Data {
	result := identity(data)
	result.DenseEmbeddings = g.denseEmbeddings()
	return result
}

func (g dataGenerator) insertSparseEmbeddings(data vectordb.Data) vectordb.Data {
	result := identity(data)
	result.SparseEmbeddings = g.sparseEmbeddings()
	return result
}

func (g dataGenerator) insertMetadata(data vectordb.Data) vectordb.Data {
	result := identity(data)
	result.Metadata = testMetadata()
	return result
}

func mapData[T any](items []T, fn func(T) vectordb.Data) []vectordb.Data {
	result := make([]vectordb.Data, len(items))
	for index, item := range items {
		result[index] = fn(item)
	}
	return result
}

func (g dataGenerator) generateBulkTestData(dataID []string) []vectordb.Data {
	return mapData(dataID, g.generateTestData)
}

func (g dataGenerator) generateBulkTestDataIdentity(dataID []string) []vectordb.Data {
	return mapData(dataID, g.generateTestDataIdentity)
}

func (g dataGenerator) insertBulkDenseEmbeddings(arrayData []vectordb.Data) []vectordb.Data {
	return mapData(arrayData, g.insertDenseEmbeddings)
}

func (g dataGenerator) insertBulkSparseEmbeddings(arrayData []vectordb.Data) []vectordb.Data {
	return mapData(arrayData, g.insertSparseEmbeddings)
}

func (g dataGenerator) insertBulkMetadata(arrayData []vectordb.Data) []vectordb.Data {
	return mapData(arrayData, g.insertMetadata)
}

func generateBulkTestDataID(dataCount int) []string {
	bulkDataID := make([]string, dataCount)

	for index := range bulkDataID {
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

func generateSequentialIndices(dim int) []uint32 {
	indices := make([]uint32, dim)

	for i := range indices {
		indices[i] = uint32(i)
	}

	return indices
}

func generateRandomIndices(dim int) []uint32 {
	indices := make([]uint32, dim)

	for i := range indices {
		indices[i] = rand.Uint32()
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

// normalizeSparseEmbedding sorts a sparse embedding by index, so embeddings
// that a backend returns in a different order can be compared.
func normalizeSparseEmbedding(embedding vectordb.SparseEmbedding) vectordb.SparseEmbedding {
	indices := append([]uint32(nil), embedding.Indices...)
	values := append([]float32(nil), embedding.Values...)

	if len(indices) != len(values) {
		return embedding
	}

	order := make([]int, len(indices))
	for i := range order {
		order[i] = i
	}

	sort.Slice(order, func(i, j int) bool {
		return indices[order[i]] < indices[order[j]]
	})

	normalized := vectordb.SparseEmbedding{
		Indices: make([]uint32, len(indices)),
		Values:  make([]float32, len(values)),
	}

	for i, originalIndex := range order {
		normalized.Indices[i] = indices[originalIndex]
		normalized.Values[i] = values[originalIndex]
	}

	return normalized
}

func normalizeSparseEmbeddingsMap(
	embeddings map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding,
) map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding {
	normalized := make(
		map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding,
		len(embeddings),
	)

	for name, embedding := range embeddings {
		normalized[name] = normalizeSparseEmbedding(embedding)
	}

	return normalized
}
