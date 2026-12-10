package weaviate

import (
	"aiml-infrastructure/internal/base/vectordb"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/weaviate/weaviate/entities/models"
)

func createWeaviateProperties(data vectordb.Data) (map[string]interface{}, error) {
	properties := map[string]interface{}{
		vectordb.DocumentIDColumnName: data.DocumentID,
		vectordb.ChunkIDColumnName:    data.ChunkID,
		vectordb.ContentColumnName:    data.Content,
		vectordb.MetadataColumnName:   data.Metadata,
	}

	if len(data.SparseEmbeddings) > 0 {
		for name, sparseEmbedding := range data.SparseEmbeddings {
			jsonData, err := json.Marshal(sparseEmbedding)
			if err != nil {
				return nil, err
			}
			properties[fmt.Sprintf("%s_%s",
				vectordb.SparseEmbeddingsColumnName,
				name)] = string(jsonData)
		}
	}

	return properties, nil
}

func createWeaviateVectors(data vectordb.Data) models.Vectors {
	vectors := make(models.Vectors, len(data.DenseEmbeddings))

	for name, denseEmbedding := range data.DenseEmbeddings {
		vectors[fmt.Sprintf("%s_%s",
			vectordb.DenseEmbeddingsColumnName,
			name)] = denseEmbedding
	}

	return vectors
}

func toWeaviateIndexType(index IndexType) (string, error) {
	switch index {
	case HNSW:
		return "hnsw", nil
	case FLAT:
		return "flat", nil
	case DYNAMIC:
		return "dynamic", nil
	case HFRESH:
		return "hfresh", nil
	default:
		return "", errors.New("index not supported")
	}
}

func toWeaviateDistanceType(distance DistanceType) (string, error) {
	switch distance {
	case COSINE:
		return "cosine", nil
	case IP:
		return "dot", nil
	case L2:
		return "l2-squared", nil
	case HAMMING:
		return "hamming", nil
	case MANHATTAN:
		return "manhattan", nil
	default:
		return "", errors.New("distance type not supported")
	}
}

func toWeaviateDataType(dataType DataFieldType) ([]string, error) {
	switch dataType {
	case DataFieldFloat:
		return []string{"number"}, nil
	case DataFieldFloatArray:
		return []string{"number[]"}, nil
	case DataFieldBool:
		return []string{"boolean"}, nil
	case DataFieldBoolArray:
		return []string{"boolean[]"}, nil
	case DataFieldText:
		return []string{"text"}, nil
	case DataFieldTextArray:
		return []string{"text[]"}, nil
	case DataFieldObject:
		return []string{"object"}, nil
	default:
		return nil, errors.New("dataType not supported")
	}
}

func collectionConfigAssertion(config vectordb.ICollectionConfig) (*CollectionConfig, error) {
	collectionConfig, ok := config.(*CollectionConfig)
	if !ok || collectionConfig == nil {
		return nil, fmt.Errorf("expected *%T, got %T", &CollectionConfig{}, config)
	}

	return collectionConfig, nil
}
