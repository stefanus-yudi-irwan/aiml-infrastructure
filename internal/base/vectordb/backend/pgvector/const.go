package pgvector

type IndexType string
type DistanceType string

var (
	HNSW    IndexType = "hnsw"
	IVFFLAT IndexType = "ivfflat"
)

var (
	COSINE    DistanceType = "cosine"
	L2        DistanceType = "euclidean"
	IP        DistanceType = "inner_product"
	MANHATTAN DistanceType = "manhattan"
)

const (
	HNSW_M_SMALL  = 16
	HNSW_M_MEDIUM = 24
	HNSW_M_LARGE  = 32
	HNSW_M_JUMBO  = 40
)

const (
	HNSW_EF_CONSTRUCTION_SMALL  = 100
	HNSW_EF_CONSTRUCTION_MEDIUM = 200
	HNSW_EF_CONSTRUCTION_LARGE  = 300
	HNSW_EF_CONSTRUCTION_JUMBO  = 400
)

const (
	IVF_NLIST_SMALL  = 128
	IVF_NLIST_MEDIUM = 1024
	IVF_NLIST_LARGE  = 4096
	IVF_NLIST_MAX    = 65536
)

const (
	DataTypeVarchar    = "varchar"
	DataTypeText       = "text"
	DataTypeUUID       = "uuid"
	DataTypeInteger    = "integer"
	DataTypeBigInteger = "bigint"
	DataTypeFloat      = "float"
	DataTypeDouble     = "double"
	DataTypeBoolean    = "bool"
	DataTypeJSON       = "json"
	DataTypeTimestamp  = "timestamp"
	DataTypeTimestampz = "timestampz"
	DataTypeVector     = "vector"
)
