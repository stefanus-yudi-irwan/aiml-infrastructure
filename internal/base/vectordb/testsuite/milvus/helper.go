package milvus

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/milvus"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"fmt"
)

func createTestCollectionConfig(collection string) milvus.CollectionConfig {
	return milvus.CollectionConfig{
		Name:        collection,
		Description: fmt.Sprintf("%s collection for integration testing", collection),
		DenseEmbeddingFields: []*milvus.DenseEmbeddingFieldConfig{
			{
				Name:       vectordb.DenseEmbedding1Name,
				DataType:   milvus.DataFieldFloatVector,
				PrimaryKey: false,
				AutoID:     false,
				Dimension:  uint32(testsuite.TEST_VECTOR_DIMENSION),
				Distance:   milvus.COSINE,
				Index:      milvus.HNSW,
				HNSW: &milvus.HNSWConfig{
					M:              milvus.HNSW_M_SMALL,
					EFConstruction: milvus.HNSW_EF_CONSTRUCTION_SMALL,
				},
				Nullable: true,
			},
			{
				Name:       vectordb.DenseEmbedding2Name,
				DataType:   milvus.DataFieldFloatVector,
				PrimaryKey: false,
				AutoID:     false,
				Dimension:  uint32(testsuite.TEST_VECTOR_DIMENSION),
				Distance:   milvus.COSINE,
				Index:      milvus.HNSW,
				HNSW: &milvus.HNSWConfig{
					M:              milvus.HNSW_M_SMALL,
					EFConstruction: milvus.HNSW_EF_CONSTRUCTION_SMALL,
				},
				Nullable: true,
			},
		},
		SparseEmbeddingFields: []*milvus.SparseEmbeddingFieldConfig{
			{
				Name:     vectordb.SparseEmbedding1Name,
				DataType: milvus.DataFieldSparseFloatVector,
				Distance: milvus.IP,
				Index:    milvus.SPARSE_INVERTED_INDEX,
				Nullable: true,
			},
			{
				Name:     vectordb.SparseEmbedding2Name,
				DataType: milvus.DataFieldSparseFloatVector,
				Distance: milvus.IP,
				Index:    milvus.SPARSE_INVERTED_INDEX,
				Nullable: true,
			},
		},
		DataFields: []*milvus.DataFieldConfig{
			{
				Name:       vectordb.IDColumnName,
				DataType:   milvus.DataFieldVarChar,
				PrimaryKey: true,
				AutoID:     false,
				MaxLength:  64,
				Nullable:   false,
			},
			{
				Name:       vectordb.DocumentIDColumnName,
				DataType:   milvus.DataFieldVarChar,
				PrimaryKey: false,
				AutoID:     false,
				MaxLength:  64,
				Nullable:   false,
			},
			{
				Name:       vectordb.ChunkIDColumnName,
				DataType:   milvus.DataFieldVarChar,
				PrimaryKey: false,
				AutoID:     false,
				MaxLength:  64,
				Nullable:   false,
			},
			{
				Name:       vectordb.ContentColumnName,
				DataType:   milvus.DataFieldVarChar,
				PrimaryKey: false,
				AutoID:     false,
				MaxLength:  65535,
				Nullable:   false,
			},
			{
				Name:       vectordb.MetadataColumnName,
				DataType:   milvus.DataFieldJSON,
				PrimaryKey: false,
				AutoID:     false,
				MaxLength:  65535,
				Nullable:   true,
			},
		},
		ShardNum: 1,
	}
}
