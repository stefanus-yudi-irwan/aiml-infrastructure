package pgvector

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/pgvector"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
)

func createTestCollectionConfig(collection string) pgvector.CollectionConfig {
	return pgvector.CollectionConfig{
		Name: collection,
		DenseEmbeddingFields: []*pgvector.DenseEmbeddingFieldConfig{
			{
				Name:      vectordb.DenseEmbedding1Name,
				Dimension: uint32(testsuite.TEST_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.DenseEmbedding2Name,
				Dimension: uint32(testsuite.TEST_VECTOR_DIMENSION),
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
				Dimension: uint32(testsuite.TEST_VECTOR_DIMENSION),
				Distance:  pgvector.COSINE,
				Index:     pgvector.HNSW,
				HNSW: &pgvector.HNSWConfig{
					M:              pgvector.HNSW_M_SMALL,
					EFConstruction: pgvector.HNSW_EF_CONSTRUCTION_SMALL,
				},
			},
			{
				Name:      vectordb.SparseEmbedding2Name,
				Dimension: uint32(testsuite.TEST_VECTOR_DIMENSION),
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
