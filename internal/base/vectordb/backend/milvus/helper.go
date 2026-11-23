package milvus

import (
	"fmt"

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
			WithIsAutoID(fieldConfig.AutoID)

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
			WithDim(int64(fieldConfig.Dimension))

		schema.WithField(field)
	}

	// 3. Sparse vector fields
	for _, fieldConfig := range config.SparseEmbeddingFields {
		field := entity.NewField().
			WithName(string(fieldConfig.Name)).
			WithDataType(entity.FieldTypeSparseVector)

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
