package milvus

import (
	"aiml-infrastructure/internal/base/vectordb"
	"errors"
	"fmt"

	"github.com/milvus-io/milvus/client/v2/entity"
)

type VectorDBConnectorConfig struct {
	Address  string
	Username string
	Password string
	Db       string
}

func (v *VectorDBConnectorConfig) Validate() error {
	if v.Address == "" {
		return errors.New("address cannot be empty")
	}

	if v.Username == "" {
		return errors.New("username cannot be empty")
	}

	if v.Password == "" {
		return errors.New("password cannot be empty")
	}

	if v.Db == "" {
		return errors.New("db cannot be empty")
	}
	return nil
}

type CollectionConfig struct {
	Name                  string
	Description           string
	DenseEmbeddingFields  []*DenseEmbeddingFieldConfig
	SparseEmbeddingFields []*SparseEmbeddingFieldConfig
	DataFields            []*DataFieldConfig
	ShardNum              uint32
}

func (v *CollectionConfig) Validate() error {
	if v.Name == "" {
		return errors.New("collection name cannot be empty")
	}

	if v.Description == "" {
		return errors.New("collection description cannot be empty")
	}

	if v.DenseEmbeddingFields == nil {
		return errors.New("dense embedding field need to have configuration")
	}

	for _, embeddingField := range v.DenseEmbeddingFields {
		if err := embeddingField.Validate(); err != nil {
			return err
		}
	}

	if v.SparseEmbeddingFields != nil {
		for _, embeddingField := range v.SparseEmbeddingFields {
			if err := embeddingField.Validate(); err != nil {
				return err
			}
		}
	}

	if v.DataFields == nil {
		return errors.New("collection data fields cannot be empty")
	}

	for _, dataField := range v.DataFields {
		if err := dataField.Validate(); err != nil {
			return err
		}
	}

	if v.ShardNum == 0 {
		return errors.New("collection shard number cannot be zero")
	}

	return nil
}

type DataFieldConfig struct {
	Name       string
	DataType   DataFieldType
	PrimaryKey bool
	AutoID     bool
	MaxLength  int
	Nullable   bool
}

func (v *DataFieldConfig) Validate() error {
	if v.Name == "" {
		return errors.New("field name cannot be empty")
	}

	if v.DataType == "" {
		return errors.New("field data type cannot be empty")
	}

	if v.MaxLength < 0 {
		return errors.New("field max length cannot be negative")
	}

	return nil
}

type SparseEmbeddingFieldConfig struct {
	Name           vectordb.SparseEmbeddingName
	DataType       DataFieldType
	Distance       DistanceType
	Index          SparseIndexType
	DropRatioBuild float64
	Nullable       bool
}

type SparseIndexType string

const (
	SPARSE_INVERTED_INDEX SparseIndexType = "SPARSE_INVERTED_INDEX"
	SPARSE_WAND           SparseIndexType = "SPARSE_WAND"
)

func (v *SparseEmbeddingFieldConfig) Validate() error {
	if v.Name == "" {
		return errors.New("field name cannot be empty")
	}

	switch v.Distance {
	case IP:
	default:
		return fmt.Errorf("unsupported vector metric: %q", v.Distance)
	}

	switch v.Index {
	case SPARSE_INVERTED_INDEX, SPARSE_WAND:
	default:
		return fmt.Errorf("unsupported sparse index algorithm: %q", v.Index)
	}

	switch v.DataType {
	case DataFieldSparseFloatVector:
	default:
		return fmt.Errorf("unsupported sparse embedding data type: %q", v.DataType)
	}

	if v.DropRatioBuild < 0 || v.DropRatioBuild > 1 {
		return fmt.Errorf("drop ratio build must be between 0 and 1, got: %f", v.DropRatioBuild)
	}

	return nil
}

type DenseEmbeddingFieldConfig struct {
	Name       vectordb.DenseEmbeddingName
	DataType   DataFieldType
	PrimaryKey bool
	AutoID     bool
	Dimension  uint32
	Distance   DistanceType
	Index      IndexType
	HNSW       *HNSWConfig
	IVF        *IVFConfig
	DISKANN    *DISKANNConfig
	Nullable   bool
}

func (v *DenseEmbeddingFieldConfig) Validate() error {
	if v.Name == "" {
		return errors.New("field name cannot be empty")
	}

	if v.DataType == "" {
		return errors.New("field data type cannot be empty")
	}

	if v.Dimension < 0 {
		return errors.New("embedding dimension cannot be negative")
	}

	if v.Index == "" {
		return errors.New("index algorithm cannot be empty")
	}

	if v.Distance == "" {
		return errors.New("Vector metric cannot be empty")
	}

	switch v.Distance {
	case COSINE, L2, IP:
	default:
		return fmt.Errorf("unsupported vector metric: %q", v.Distance)
	}

	switch v.Index {
	case HNSW:
		if v.HNSW == nil {
			return errors.New("HNSW config cannot be nil for HNSW algorithm")
		}
		return v.HNSW.Validate()
	case IVFFLAT, IVFPQ, IVFSQ8, GPUIVFFLAT, GPUIVFPQ:
		if v.IVF == nil {
			return fmt.Errorf("IVF config cannot be nil for %s algorithm", v.Index)
		}
		return v.IVF.Validate(v.Index)
	case DISKANN:
		if v.DISKANN == nil {
			return errors.New("DISKANN config cannot be nil for DISKANN algorithm")
		}
		return v.DISKANN.Validate()
	case FLAT:
		return nil
	default:
		return fmt.Errorf("unsupported vector index algorithm: %q", v.Index)
	}

}

type IndexType string

const (
	HNSW       IndexType = "HNSW"
	FLAT       IndexType = "FLAT"
	DISKANN    IndexType = "DISKANN"
	IVFFLAT    IndexType = "IVF_FLAT"
	IVFPQ      IndexType = "IVF_PQ"
	IVFSQ8     IndexType = "IVF_SQ8"
	GPUIVFFLAT IndexType = "GPU_IVF_FLAT"
	GPUIVFPQ   IndexType = "GPU_IVF_PQ"
)

type DistanceType string

var (
	COSINE    DistanceType = "COSINE"
	L2        DistanceType = "L2"
	IP        DistanceType = "IP"
	MANHATTAN DistanceType = "MANHATTAN"
)

// HNSW graph connectivity.
const (
	HNSW_M_SMALL  = 16
	HNSW_M_MEDIUM = 24
	HNSW_M_LARGE  = 32
	HNSW_M_JUMBO  = 40
)

// HNSW index construction.
const (
	HNSW_EF_CONSTRUCTION_SMALL  = 100
	HNSW_EF_CONSTRUCTION_MEDIUM = 200
	HNSW_EF_CONSTRUCTION_LARGE  = 300
	HNSW_EF_CONSTRUCTION_JUMBO  = 400
)

// IVF index cluster count.
const (
	IVF_NLIST_SMALL  = 128
	IVF_NLIST_MEDIUM = 1024
	IVF_NLIST_LARGE  = 4096
	IVF_NLIST_MAX    = 65536
)

// IVF_PQ number of sub-vectors.
const (
	IVFPQ_M_SMALL  = 4
	IVFPQ_M_MEDIUM = 8
	IVFPQ_M_LARGE  = 16
	IVFPQ_M_JUMBO  = 32
)

// IVF_PQ bits per sub-vector code.
const (
	IVFPQ_NBITS_SMALL  = 4
	IVFPQ_NBITS_MEDIUM = 8
	IVFPQ_NBITS_LARGE  = 16
)

// DISKANN graph connectivity.
const (
	DISKANN_MAX_DEGREE_SMALL  = 16
	DISKANN_MAX_DEGREE_MEDIUM = 32
	DISKANN_MAX_DEGREE_LARGE  = 56
)

// DISKANN search list size.
const (
	DISKANN_SEARCH_LIST_SMALL  = 32
	DISKANN_SEARCH_LIST_MEDIUM = 64
	DISKANN_SEARCH_LIST_LARGE  = 128
)

type HNSWConfig struct {
	M              int
	EFConstruction int
}

func (v *HNSWConfig) Validate() error {
	if v.M < HNSW_M_SMALL || v.M > HNSW_M_JUMBO {
		return fmt.Errorf("hnsw m value must be between %d and %d",
			HNSW_M_SMALL,
			HNSW_M_JUMBO)
	}

	if v.EFConstruction < HNSW_EF_CONSTRUCTION_SMALL || v.EFConstruction > HNSW_EF_CONSTRUCTION_JUMBO {
		return fmt.Errorf("hnsw efconstruction value must be between %d and %d",
			HNSW_EF_CONSTRUCTION_SMALL,
			HNSW_EF_CONSTRUCTION_JUMBO)
	}

	return nil
}

type IVFConfig struct {
	NList  int
	M      int
	NBits  int
	NProbe int
}

func (v *IVFConfig) Validate(algorithm IndexType) error {
	if v == nil {
		return errors.New("IVF config cannot be nil")
	}

	if v.NList < IVF_NLIST_SMALL || v.NList > IVF_NLIST_MAX {
		return fmt.Errorf("IVF NList must be between %d and %d",
			IVF_NLIST_SMALL,
			IVF_NLIST_MAX)
	}

	if v.NProbe < IVF_NLIST_SMALL || v.NProbe > v.NList {
		return fmt.Errorf("IVF NProbe must be between %d and %d",
			IVF_NLIST_SMALL,
			v.NList)
	}

	switch algorithm {
	case IVFPQ, GPUIVFPQ:
		if v.M < IVFPQ_M_SMALL {
			return fmt.Errorf("IVF_PQ M must be greater than %d",
				IVFPQ_M_SMALL)
		}

		if v.NBits < IVFPQ_NBITS_SMALL || v.NBits > IVFPQ_NBITS_LARGE {
			return fmt.Errorf("IVF_PQ NBits must be between %d and %d",
				IVFPQ_NBITS_SMALL,
				IVFPQ_NBITS_LARGE)
		}

	case IVFFLAT, IVFSQ8, GPUIVFFLAT:
		// These algorithms do not require PQ-specific parameters.
	default:
		return fmt.Errorf("unsupported IVF algorithm: %q", algorithm)
	}

	return nil
}

type DISKANNConfig struct {
	MaxDegree      int
	SearchListSize int
}

func (v *DISKANNConfig) Validate() error {
	if v == nil {
		return errors.New("DISKANN config cannot be nil")
	}

	if v.MaxDegree <= DISKANN_MAX_DEGREE_SMALL {
		return fmt.Errorf("DISKANN MaxDegree must be greater than %d",
			DISKANN_MAX_DEGREE_SMALL,
		)
	}

	if v.SearchListSize <= DISKANN_SEARCH_LIST_SMALL {
		return fmt.Errorf("DISKANN SearchListSize must be greater than %d",
			DISKANN_SEARCH_LIST_SMALL)
	}

	return nil
}

type DataFieldType string

var (
	DataFieldBool              DataFieldType = "bool"
	DataFieldInt8              DataFieldType = "int8"
	DataFieldInt16             DataFieldType = "int16"
	DataFieldInt32             DataFieldType = "int32"
	DataFieldInt64             DataFieldType = "int64"
	DataFieldFloat             DataFieldType = "float"
	DataFieldDouble            DataFieldType = "double"
	DataFieldString            DataFieldType = "string"
	DataFieldVarChar           DataFieldType = "varchar"
	DataFieldArray             DataFieldType = "array"
	DataFieldJSON              DataFieldType = "json"
	DataFieldGeometry          DataFieldType = "geometry"
	DataFieldTimestamptz       DataFieldType = "timestamptz"
	DataFieldBinaryVector      DataFieldType = "binary_vector"
	DataFieldFloatVector       DataFieldType = "float_vector"
	DataFieldFloat16Vector     DataFieldType = "float16_vector"
	DataFieldBFloat16Vector    DataFieldType = "bfloat16_vector"
	DataFieldSparseFloatVector DataFieldType = "sparse_float_vector"
	DataFieldInt8Vector        DataFieldType = "int8_vector"
)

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
