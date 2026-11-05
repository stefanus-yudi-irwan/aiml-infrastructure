package pgvector

import (
	"aiml-infrastructure/internal/base/vectordb"
	"errors"
	"fmt"
	"strings"
	"time"
)

type VectorDBConnectorConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

func (v *VectorDBConnectorConfig) Validate() error {
	if v.Host == "" {
		return errors.New("host cannot be empty")
	}

	if v.Port == 0 {
		return errors.New("port cannot be zero")
	}

	if v.User == "" {
		return errors.New("user cannot be empty")
	}

	if v.Password == "" {
		return errors.New("password cannot be empty")
	}

	if v.Database == "" {
		return errors.New("database cannot be empty")
	}

	if v.SSLMode != "enable" && v.SSLMode != "disable" {
		return errors.New("undefined or empty ssl mode")
	}

	if v.MaxConns == 0 {
		return errors.New("max conns cannot be zero")
	}

	if v.MinConns == 0 {
		return errors.New("min conns cannot be zero")
	}

	if v.MaxConnLifetime == 0 {
		return errors.New("max conns lifetime cannot be zero")
	}

	if v.MaxConnIdleTime == 0 {
		return errors.New("max conns idletime cannot be zero")
	}

	return nil
}

type CollectionConfig struct {
	CollectionName        string
	DenseEmbeddingFields  []*DenseEmbeddingFieldConfig
	SparseEmbeddingFields []*SparseEmbeddingFieldConfig
	DataFields            []*DataFieldConfig
}

func (v *CollectionConfig) Validate() error {
	if v.CollectionName == "" {
		return errors.New("collection name cannot be empty")
	}

	if len(strings.Split(v.CollectionName, ".")) != 2 {
		return errors.New("collection name should be include schema and table name")
	}

	if v.DenseEmbeddingFields == nil {
		return errors.New("embedding field need to have configuration")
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
		return errors.New("collection fields cannot be empty")
	}

	primaryKeyCount := 0
	for _, dataField := range v.DataFields {
		if err := dataField.Validate(); err != nil {
			return err
		}

		if dataField.PrimaryKey {
			primaryKeyCount++
		}
	}

	if primaryKeyCount > 1 {
		return errors.New("collection cannot have multiple primary key fields")
	}

	if primaryKeyCount == 0 {
		return errors.New("collection should have a primary key")
	}

	return nil
}

type DataFieldConfig struct {
	Name       string
	DataType   string
	PrimaryKey bool
	MaxLength  int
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
	Name      vectordb.SparseEmbeddingName
	Dimension uint32
	Distance  DistanceType
	Index     IndexType
	HNSW      *HNSWConfig
}

func (v *SparseEmbeddingFieldConfig) Validate() error {
	if v.Name == "" {
		return errors.New("sparse field name cannot be empty")
	}

	if v.Dimension == 0 {
		return errors.New("sparse field dimensions must be greater than zero")
	}

	if v.Dimension > 1_000_000_000 {
		return errors.New("sparse field dimensions exceed pgvector limit")
	}

	switch v.Distance {
	case COSINE, L2, IP, MANHATTAN:
	default:
		return errors.New("invalid distance type")
	}

	if v.Index != HNSW {
		return errors.New("pgvector sparsevec only support HNSW indexing")
	}

	if v.Index == HNSW {
		if err := v.HNSW.Validate(); err != nil {
			return err
		}
	}

	return nil
}

type DenseEmbeddingFieldConfig struct {
	Name      vectordb.DenseEmbeddingName
	Dimension uint32
	Distance  DistanceType
	Index     IndexType
	HNSW      *HNSWConfig
	IVF       *IVFConfig
}

func (v *DenseEmbeddingFieldConfig) Validate() error {
	if v.Name == "" {
		return errors.New("field name cannot be empty")
	}

	if v.Dimension < 0 {
		return errors.New("embedding dimension cannot be negative")
	}

	switch v.Distance {
	case COSINE, L2, IP, MANHATTAN:
	default:
		return errors.New("invalid distance type")
	}

	switch v.Index {
	case HNSW:
		if err := v.HNSW.Validate(); err != nil {
			return err
		}
	case IVFFLAT:
		if err := v.IVF.Validate(); err != nil {
			return err
		}
	default:
		return errors.New("invalid index type")
	}

	return nil
}

type IndexType string

var (
	HNSW    IndexType = "hnsw"
	IVFFLAT IndexType = "ivfflat"
)

type DistanceType string

var (
	COSINE    DistanceType = "cosine"
	L2        DistanceType = "euclidean"
	IP        DistanceType = "inner_product"
	MANHATTAN DistanceType = "manhattan"
)

// HNSW graph connectivity
const (
	HNSW_M_SMALL  = 16
	HNSW_M_MEDIUM = 24
	HNSW_M_LARGE  = 32
	HNSW_M_JUMBO  = 40
)

// HNSW index construction
const (
	HNSW_EF_CONSTRUCTION_SMALL  = 100
	HNSW_EF_CONSTRUCTION_MEDIUM = 200
	HNSW_EF_CONSTRUCTION_LARGE  = 300
	HNSW_EF_CONSTRUCTION_JUMBO  = 400
)

// IVF index cluster count
const (
	IVF_NLIST_SMALL  = 128
	IVF_NLIST_MEDIUM = 1024
	IVF_NLIST_LARGE  = 4096
	IVF_NLIST_MAX    = 65536
)

type HNSWConfig struct {
	M              int
	EFConstruction int
}

func (v *HNSWConfig) Validate() error {
	if v == nil {
		return errors.New("hnsw config cannot be nil")
	}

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
	IVFFlatLists int
}

func (v *IVFConfig) Validate() error {
	if v == nil {
		return errors.New("ivf config cannot be nil")
	}

	if v.IVFFlatLists < IVF_NLIST_SMALL || v.IVFFlatLists > IVF_NLIST_MAX {
		return fmt.Errorf("IVF NList must be between %d and %d",
			IVF_NLIST_SMALL,
			IVF_NLIST_MAX)
	}

	return nil
}
