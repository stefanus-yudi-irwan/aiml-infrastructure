package milvus

import (
	"aiml-infrastructure/internal/base/vectordb"
	"encoding/json"
	"fmt"

	"github.com/milvus-io/milvus/client/v2/column"
	"github.com/milvus-io/milvus/client/v2/entity"
	"github.com/milvus-io/milvus/client/v2/index"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

func createCollectionOption(config CollectionConfig) (milvusclient.CreateCollectionOption, error) {

	schema := entity.NewSchema().
		WithName(config.Name).
		WithDescription(config.Description)

	// 1. Scalar fields
	for _, fieldConfig := range config.DataFields {
		dataType, err := toMilvusDataType(fieldConfig.DataType)
		if err != nil {
			return nil, err
		}

		field := entity.NewField().
			WithName(fieldConfig.Name).
			WithDataType(dataType).
			WithIsPrimaryKey(fieldConfig.PrimaryKey).
			WithIsAutoID(fieldConfig.AutoID).
			WithNullable(fieldConfig.Nullable)

		if fieldConfig.MaxLength > 0 {
			field.WithMaxLength(int64(fieldConfig.MaxLength))
		}
		schema.WithField(field)
	}

	// 2. Dense vector fields
	for _, fieldConfig := range config.DenseEmbeddingFields {
		field := entity.NewField().
			WithName(string(fieldConfig.Name)).
			WithDataType(entity.FieldTypeFloatVector).
			WithDim(int64(fieldConfig.Dimension)).
			WithNullable(fieldConfig.Nullable)

		schema.WithField(field)
	}

	// 3. Sparse vector fields
	for _, fieldConfig := range config.SparseEmbeddingFields {
		field := entity.NewField().
			WithName(string(fieldConfig.Name)).
			WithDataType(entity.FieldTypeSparseVector).
			WithNullable(fieldConfig.Nullable)

		schema.WithField(field)
	}

	option := milvusclient.NewCreateCollectionOption(
		config.Name,
		schema,
	)

	if config.ShardNum > 0 {
		option.WithShardNum(int32(config.ShardNum))
	}

	return option, nil
}

func toMilvusDistance(distance DistanceType) (entity.MetricType, error) {
	switch distance {
	case COSINE:
		return entity.COSINE, nil

	case L2:
		return entity.L2, nil

	case IP:
		return entity.IP, nil

	default:
		return "", fmt.Errorf(
			"unsupported Milvus distance metric: %s",
			distance,
		)
	}
}

func createDenseIndex(config *DenseEmbeddingFieldConfig) (index.Index, error) {
	metric, err := toMilvusDistance(config.Distance)
	if err != nil {
		return nil, err
	}

	switch config.Index {
	case HNSW:
		return index.NewHNSWIndex(
			metric,
			config.HNSW.M,
			config.HNSW.EFConstruction,
		), nil

	case FLAT:
		return index.NewFlatIndex(metric), nil

	case IVFFLAT:
		return index.NewIvfFlatIndex(
			metric,
			config.IVF.NList,
		), nil

	case IVFPQ:
		return index.NewIvfPQIndex(
			metric,
			config.IVF.NList,
			config.IVF.M,
			config.IVF.NBits,
		), nil

	case IVFSQ8:

		return index.NewIvfSQ8Index(
			metric,
			config.IVF.NList,
		), nil

	case GPUIVFFLAT:
		return index.NewGPUIVPFlatIndex(metric), nil

	case GPUIVFPQ:
		return index.NewGPUIVPPQIndex(metric), nil

	case DISKANN:
		return index.NewDiskANNIndex(metric), nil

	default:
		return nil, fmt.Errorf(
			"unsupported dense index algorithm: %s",
			config.Index,
		)
	}
}

func createSparseIndex(config *SparseEmbeddingFieldConfig) (index.Index, error) {
	switch config.Index {
	case SPARSE_INVERTED_INDEX:
		return index.NewSparseInvertedIndex(
			index.MetricType(config.Distance),
			config.DropRatioBuild,
		), nil

	case SPARSE_WAND:
		return index.NewSparseWANDIndex(
			index.MetricType(config.Distance),
			config.DropRatioBuild,
		), nil

	default:
		return nil, fmt.Errorf(
			"unsupported sparse index algorithm: %s",
			config.Index,
		)
	}
}

func toMilvusSparseEmbedding(embedding vectordb.SparseEmbedding) (entity.SparseEmbedding, error) {
	sparseVector, err := entity.NewSliceSparseEmbedding(
		embedding.Indices,
		embedding.Values,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to create Milvus sparse embedding: %w",
			err,
		)
	}

	return sparseVector, nil
}

func buildUpsertOption(collection string, arrayData []vectordb.Data) (milvusclient.UpsertOption, error) {
	if len(arrayData) == 0 {
		return nil, fmt.Errorf("no data provided")
	}

	rowCount := len(arrayData)

	// build required columns
	ids := make([]string, rowCount)
	documentIDs := make([]string, rowCount)
	chunkIDs := make([]string, rowCount)
	contents := make([]string, rowCount)

	for index, data := range arrayData {
		ids[index] = data.ID
		documentIDs[index] = data.DocumentID
		chunkIDs[index] = data.ChunkID
		contents[index] = data.Content
	}

	optionalColumns := make([]column.Column, 0)

	// 2. Collect all dense embedding field names.
	denseNames := make(map[vectordb.DenseEmbeddingName]struct{})

	for _, data := range arrayData {
		for name := range data.DenseEmbeddings {
			denseNames[name] = struct{}{}
		}
	}

	// 3. Build dense vector columns.
	for name := range denseNames {
		vectors := make([][]float32, 0, rowCount)
		validData := make([]bool, rowCount)

		dimension := 0

		for i, data := range arrayData {
			embedding, exists := data.DenseEmbeddings[name]

			if !exists {
				validData[i] = false
				continue
			}

			if len(embedding) == 0 {
				return nil, fmt.Errorf(
					"empty dense embedding for field %q at row %d",
					name, i,
				)
			}

			if dimension == 0 {
				dimension = len(embedding)
			} else if len(embedding) != dimension {
				return nil, fmt.Errorf(
					"inconsistent dimension for dense field %q at row %d: expected %d, got %d",
					name, i, dimension, len(embedding),
				)
			}

			vectors = append(vectors, embedding)
			validData[i] = true
		}

		denseColumn := column.NewColumnFloatVector(
			string(name),
			dimension,
			vectors,
		)

		optionalColumns = append(optionalColumns, denseColumn)
	}

	// 4. Collect all sparse embedding field names.
	sparseNames := make(map[vectordb.SparseEmbeddingName]struct{})

	for _, data := range arrayData {
		for name := range data.SparseEmbeddings {
			sparseNames[name] = struct{}{}
		}
	}

	// 5. Build sparse vector columns.
	for name := range sparseNames {
		vectors := make([]entity.SparseEmbedding, 0, rowCount)
		validData := make([]bool, rowCount)

		for i, data := range arrayData {
			embedding, exists := data.SparseEmbeddings[name]

			if !exists {
				validData[i] = false
				continue
			}

			sparseEmbedding, err := toMilvusSparseEmbedding(embedding)
			if err != nil {
				return nil, fmt.Errorf(
					"failed to convert sparse embedding %q at row %d: %w",
					name, i, err,
				)
			}

			vectors = append(vectors, sparseEmbedding)
			validData[i] = true
		}

		sparseColumn := column.NewColumnSparseVectors(
			string(name),
			vectors,
		)

		optionalColumns = append(optionalColumns, sparseColumn)
	}

	// 6. Build metadata column.
	hasMetadata := false

	for _, data := range arrayData {
		if data.Metadata != nil {
			hasMetadata = true
			break
		}
	}

	if hasMetadata {
		metadataValues := make([][]byte, 0, rowCount)
		validData := make([]bool, rowCount)

		for i, data := range arrayData {
			if data.Metadata == nil {
				validData[i] = false
				continue
			}

			metadata, err := json.Marshal(data.Metadata)
			if err != nil {
				return nil, fmt.Errorf(
					"failed to marshal metadata at row %d: %w",
					i, err,
				)
			}

			metadataValues = append(metadataValues, metadata)
			validData[i] = true
		}

		metadataColumn := column.NewColumnJSONBytes(
			string(vectordb.MetadataColumnName),
			metadataValues,
		)

		optionalColumns = append(optionalColumns, metadataColumn)
	}

	// 7. Build the Upsert option.
	option := milvusclient.NewColumnBasedInsertOption(collection).
		WithVarcharColumn(string(vectordb.IDColumnName), ids).
		WithVarcharColumn(string(vectordb.DocumentIDColumnName), documentIDs).
		WithVarcharColumn(string(vectordb.ChunkIDColumnName), chunkIDs).
		WithVarcharColumn(string(vectordb.ContentColumnName), contents).
		WithColumns(optionalColumns...).
		WithPartialUpdate(true)

	return option, nil
}

func toMilvusDataType(dataType DataFieldType) (entity.FieldType, error) {
	switch dataType {
	case DataFieldBool:
		return entity.FieldTypeBool, nil
	case DataFieldInt8:
		return entity.FieldTypeInt8, nil
	case DataFieldInt16:
		return entity.FieldTypeInt16, nil
	case DataFieldInt32:
		return entity.FieldTypeInt32, nil
	case DataFieldInt64:
		return entity.FieldTypeInt64, nil
	case DataFieldFloat:
		return entity.FieldTypeFloat, nil
	case DataFieldDouble:
		return entity.FieldTypeDouble, nil
	case DataFieldString:
		return entity.FieldTypeString, nil
	case DataFieldVarChar:
		return entity.FieldTypeVarChar, nil
	case DataFieldArray:
		return entity.FieldTypeArray, nil
	case DataFieldJSON:
		return entity.FieldTypeJSON, nil
	case DataFieldGeometry:
		return entity.FieldTypeGeometry, nil
	case DataFieldTimestamptz:
		return entity.FieldTypeTimestamptz, nil
	case DataFieldBinaryVector:
		return entity.FieldTypeBinaryVector, nil
	case DataFieldFloatVector:
		return entity.FieldTypeFloatVector, nil
	case DataFieldFloat16Vector:
		return entity.FieldTypeFloat16Vector, nil
	case DataFieldBFloat16Vector:
		return entity.FieldTypeBFloat16Vector, nil
	case DataFieldSparseFloatVector:
		return entity.FieldTypeSparseVector, nil
	case DataFieldInt8Vector:
		return entity.FieldTypeInt8Vector, nil
	default:
		return entity.FieldTypeNone, fmt.Errorf(
			"unsupported Milvus data type: %q", dataType,
		)
	}
}

func collectionConfigAssertion(config vectordb.ICollectionConfig) (*CollectionConfig, error) {
	collectionConfig, ok := config.(*CollectionConfig)
	if !ok || collectionConfig == nil {
		return nil, fmt.Errorf("expected *%T, got %T", &CollectionConfig{}, config)
	}

	return collectionConfig, nil
}
