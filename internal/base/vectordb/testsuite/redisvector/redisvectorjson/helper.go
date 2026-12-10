package redisvectorjson

import (
	"aiml-infrastructure/internal/base/vectordb"
	"aiml-infrastructure/internal/base/vectordb/backend/redisvector/redisvectorjson"
	"aiml-infrastructure/internal/base/vectordb/testsuite"
	"fmt"
)

func createTestCollectionConfig(collection string) redisvectorjson.CollectionConfig {
	collectionConfig := redisvectorjson.CollectionConfig{
		Name: collection,
		SparseEmbeddingFields: []*redisvectorjson.SparseEmbeddingFieldConfig{
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.SparseEmbeddingsColumnName,
					vectordb.SparseEmbedding1Name),
			},
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.SparseEmbeddingsColumnName,
					vectordb.SparseEmbedding2Name),
			},
		},
		DenseEmbeddingFields: []*redisvectorjson.DenseEmbeddingFieldConfig{
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.DenseEmbeddingsColumnName,
					vectordb.DenseEmbedding1Name),
				DataType:   redisvectorjson.VECTOR_FLOAT32,
				Dimension:  testsuite.TEST_VECTOR_DIMENSION,
				Distance:   redisvectorjson.COSINE,
				Index:      redisvectorjson.HNSW,
				InitialCap: 1000,
				HNSW: &redisvectorjson.HNSWConfig{
					M:              redisvectorjson.HNSW_M_SMALL,
					EFConstruction: redisvectorjson.HNSW_EF_CONSTRUCTION_SMALL,
					EFRuntime:      redisvectorjson.HNSW_EF_RUNTIME_SMALL,
				},
			},
			{
				Name: fmt.Sprintf("%s.%s",
					vectordb.DenseEmbeddingsColumnName,
					vectordb.DenseEmbedding2Name),
				DataType:   redisvectorjson.VECTOR_FLOAT32,
				Dimension:  testsuite.TEST_VECTOR_DIMENSION,
				Distance:   redisvectorjson.COSINE,
				Index:      redisvectorjson.HNSW,
				InitialCap: 1000,
				HNSW: &redisvectorjson.HNSWConfig{
					M:              redisvectorjson.HNSW_M_SMALL,
					EFConstruction: redisvectorjson.HNSW_EF_CONSTRUCTION_SMALL,
					EFRuntime:      redisvectorjson.HNSW_EF_RUNTIME_SMALL,
				},
			},
		},
		DataFields: []*redisvectorjson.DataFieldConfig{
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.IDColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.DocumentIDColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.ChunkIDColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeText,
				TextField: &redisvectorjson.TextFieldConfig{
					Name: vectordb.ContentColumnName,
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.person",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.place",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.organization",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.product",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
			{
				Type: redisvectorjson.FieldTypeTag,
				TagField: &redisvectorjson.TagFieldConfig{
					Name: fmt.Sprintf("%s.event",
						vectordb.MetadataColumnName),
					Separator: ",",
				},
			},
		},
	}
	return collectionConfig
}
