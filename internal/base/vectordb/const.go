package vectordb

type SparseEmbeddingName string
type DenseEmbeddingName string

var RegisteredSparseEmbedding = map[SparseEmbeddingName]struct{}{
	SparseEmbedding1Name: {},
	SparseEmbedding2Name: {},
}

var RegisteredDenseEmbedding = map[DenseEmbeddingName]struct{}{
	DenseEmbedding1Name: {},
	DenseEmbedding2Name: {},
}

var (
	SparseEmbedding1Name SparseEmbeddingName = "sparse_1"
	SparseEmbedding2Name SparseEmbeddingName = "sparse_2"
)

var (
	DenseEmbedding1Name DenseEmbeddingName = "dense_1"
	DenseEmbedding2Name DenseEmbeddingName = "dense_2"
)

var (
	IDColumnName               string = "id"
	DocumentIDColumnName       string = "document_id"
	ChunkIDColumnName          string = "chunk_id"
	ContentColumnName          string = "content"
	SparseEmbeddingsColumnName string = "sparse_embeddings"
	DenseEmbeddingsColumnName  string = "dense_embeddings"
	MetadataColumnName         string = "metadata"
)
