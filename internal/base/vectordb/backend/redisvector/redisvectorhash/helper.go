package redisvectorhash

import (
	"aiml-infrastructure/internal/base/vectordb"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-redis/redis/v8"
)

func convertEmbeddingFloat32toEmbeddingByte(embeddingFloat32 []float32) ([]byte, error) {
	if len(embeddingFloat32) == 0 {
		return nil, errors.New("empty vector value")
	}
	embeddingByte := new(bytes.Buffer)
	if err := binary.Write(embeddingByte, binary.LittleEndian, embeddingFloat32); err != nil {
		return nil, fmt.Errorf("failed to encode vector: %w", err)
	}
	return embeddingByte.Bytes(), nil
}

func convertEmbeddingBytetoEmbeddingFloat32(embeddingByte []byte) ([]float32, error) {
	if len(embeddingByte) == 0 {
		return nil, errors.New("empty vector value")
	}
	embeddingFloat32 := make([]float32, len(embeddingByte)/4)
	if err := binary.Read(bytes.NewReader(embeddingByte), binary.LittleEndian, &embeddingFloat32); err != nil {
		return nil, fmt.Errorf("failed to decode vector: %w", err)
	}
	return embeddingFloat32, nil
}

func createIndexPrefix(indexName string) string {
	return indexName + ":"
}

func createDataKey(collection string, id string) (string, error) {
	if collection == "" {
		return "", errors.New("empty collection name")
	}
	if id == "" {
		return "", errors.New("empty vector ID")
	}
	return collection + ":" + id, nil
}

func createIdentityHash(data vectordb.Data) map[string]interface{} {
	identityHash := make(map[string]interface{})
	identityHash[vectordb.IDColumnName] = data.ID
	identityHash[vectordb.DocumentIDColumnName] = data.DocumentID
	identityHash[vectordb.ChunkIDColumnName] = data.ChunkID
	identityHash[vectordb.ContentColumnName] = data.Content

	return identityHash
}

func createDenseEmbeddingHash(data vectordb.Data) (map[string]interface{}, error) {

	denseEmbeddingHash := make(map[string]interface{})

	for embeddingName, embedding := range data.DenseEmbeddings {
		embeddingByte, err := convertEmbeddingFloat32toEmbeddingByte(
			embedding,
		)
		if err != nil {
			return nil, err
		}

		denseEmbeddingHash[fmt.Sprintf("%s:%s",
			vectordb.DenseEmbeddingsColumnName,
			embeddingName)] = embeddingByte
	}

	return denseEmbeddingHash, nil
}

func createSparseEmbeddingHash(data vectordb.Data) (map[string]interface{}, error) {
	sparseEmbeddingHash := make(map[string]interface{})

	for embeddingName, embedding := range data.SparseEmbeddings {
		sparseEmbeddingJson, err := json.Marshal(embedding)
		if err != nil {
			return nil, err
		}
		sparseEmbeddingHash[fmt.Sprintf("%s:%s",
			vectordb.SparseEmbeddingsColumnName,
			embeddingName)] = sparseEmbeddingJson
	}

	return sparseEmbeddingHash, nil
}

func createMetadataHash(data vectordb.Data) (map[string]interface{}, error) {
	metadataHash := make(map[string]interface{}, len(data.Metadata))

	metadataJson, err := json.Marshal(data.Metadata)
	if err != nil {
		return nil, err
	}
	metadataHash[vectordb.MetadataColumnName] = metadataJson

	for key, value := range data.Metadata {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		metadataHash[fmt.Sprintf("%s:%s",
			vectordb.MetadataColumnName,
			key)] = string(encoded)
	}
	return metadataHash, nil
}

func createVectorMetadataHash(vectorHash, metadataHash map[string]interface{}) map[string]interface{} {
	vectorMetadataHash := make(map[string]interface{}, len(vectorHash)+len(metadataHash))
	for vectorKey, vectorValue := range vectorHash {
		vectorMetadataHash[vectorKey] = vectorValue
	}
	for metadataKey, metadataValue := range vectorHash {
		vectorMetadataHash[metadataKey] = metadataValue
	}
	return vectorMetadataHash
}

func queueUpsert(ctx context.Context, pipe redis.Pipeliner, collection string, data vectordb.Data) error {
	hashKey, err := createDataKey(collection, data.ID)
	if err != nil {
		return fmt.Errorf("fail to create data key: %v", data.ID)
	}

	hashValues := createIdentityHash(data)

	if data.DenseEmbeddings != nil {
		vectorHash, err := createDenseEmbeddingHash(data)
		if err != nil {
			return fmt.Errorf("fail to create denseEmbeddingHash: %v", data.ID)
		}
		for key, value := range vectorHash {
			hashValues[key] = value
		}
	}

	if data.SparseEmbeddings != nil {
		sparseEmbeddingHash, err := createSparseEmbeddingHash(data)
		if err != nil {
			return fmt.Errorf("fail to create sparseEmbeddingHash: %v", data.ID)
		}
		for key, value := range sparseEmbeddingHash {
			hashValues[key] = value
		}
	}

	if data.Metadata != nil {
		metadataHash, err := createMetadataHash(data)
		if err != nil {
			return fmt.Errorf("fail to create metadataHash: %v", data.ID)
		}
		for key, value := range metadataHash {
			hashValues[key] = value
		}
	}

	pipe.HSet(ctx, hashKey, hashValues)

	return nil
}

func queueDelete(ctx context.Context, pipe redis.Pipeliner, collection string, ids ...string) error {

	keys := make([]string, 0, len(ids))

	for _, id := range ids {
		hashKey, err := createDataKey(collection, id)
		if err != nil {
			return fmt.Errorf("fail to create dataKey: %v", id)
		}
		keys = append(keys, hashKey)

	}

	if len(keys) > 0 {
		pipe.Del(ctx, keys...)
	}

	return nil
}

func collectionConfigAssertion(config vectordb.ICollectionConfig) (*CollectionConfig, error) {
	collectionConfig, ok := config.(*CollectionConfig)
	if !ok || collectionConfig == nil {
		return nil, fmt.Errorf("expected *%T, got %T", &CollectionConfig{}, config)
	}

	return collectionConfig, nil
}
