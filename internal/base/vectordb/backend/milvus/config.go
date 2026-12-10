package milvus

import (
	"aiml-infrastructure/internal/base/vectordb"
	"errors"
	"fmt"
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
