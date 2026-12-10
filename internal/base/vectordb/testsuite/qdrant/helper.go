package qdrant

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/qdrant"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
)

func createTestCollectionConfig(collection string) qdrant.CollectionConfig {
	return qdrant.CollectionConfig{
		Name: collection,
		DenseEmbeddingFields: []*qdrant.DenseEmbeddingFieldConfig{
			{
				Name:      vectordb.DenseEmbedding1Name,
				Dimension: testsuite.TEST_VECTOR_DIMENSION,
				Distance:  qdrant.COSINE,
				Index:     qdrant.HNSW,
				HNSW: &qdrant.HNSWConfig{
					M:                 qdrant.HNSW_M_SMALL,
					EFConstruction:    qdrant.HNSW_EF_CONSTRUCTION_SMALL,
					FullScanThreshold: qdrant.HNSW_FULL_SCAN_THRESHOLD_SMALL,
				},
			},
			{
				Name:      vectordb.DenseEmbedding2Name,
				Dimension: testsuite.TEST_VECTOR_DIMENSION,
				Distance:  qdrant.COSINE,
				Index:     qdrant.HNSW,
				HNSW: &qdrant.HNSWConfig{
					M:                 qdrant.HNSW_M_SMALL,
					EFConstruction:    qdrant.HNSW_EF_CONSTRUCTION_SMALL,
					FullScanThreshold: qdrant.HNSW_FULL_SCAN_THRESHOLD_SMALL,
				},
			},
		},
		SparseEmbeddingFields: []*qdrant.SparseEmbeddingFieldConfig{
			{
				Name: vectordb.SparseEmbedding1Name,
			},
			{
				Name: vectordb.SparseEmbedding2Name,
			},
		},
		DataFields: []*qdrant.DataFieldConfig{
			{Name: "person", Type: qdrant.DataFieldKeyword},
			{Name: "place", Type: qdrant.DataFieldKeyword},
			{Name: "organization", Type: qdrant.DataFieldKeyword},
			{Name: "product", Type: qdrant.DataFieldKeyword},
			{Name: "event", Type: qdrant.DataFieldKeyword},
			{Name: "title", Type: qdrant.DataFieldText},
			{Name: "tags", Type: qdrant.DataFieldKeyword},
			{Name: "description", Type: qdrant.DataFieldText},
			{Name: "float_data", Type: qdrant.DataFieldFloat},
			{Name: "boolean_data", Type: qdrant.DataFieldBool},
			{Name: "float_array", Type: qdrant.DataFieldFloat},
			{Name: "boolean_array", Type: qdrant.DataFieldBool},
		},
		ShardNumber:            2,
		ReplicationFactor:      2,
		WriteConsistencyFactor: 2,
	}
}
