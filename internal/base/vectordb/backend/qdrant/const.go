package qdrant

type IndexType string
type DistanceType string
type DataFieldType string

var (
	HNSW IndexType = "hnsw"
)

var (
	COSINE    DistanceType = "cosine"
	L2        DistanceType = "euclidean"
	IP        DistanceType = "inner_product"
	MANHATTAN DistanceType = "manhattan"
)

var (
	DataFieldKeyword DataFieldType = "keyword"
	DataFieldInteger DataFieldType = "integer"
	DataFieldFloat   DataFieldType = "float"
	DataFieldBool    DataFieldType = "bool"
	DataFieldText    DataFieldType = "text"
	DataFieldUUID    DataFieldType = "uuid"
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
	HNSW_FULL_SCAN_THRESHOLD_SMALL  = 1000
	HNSW_FULL_SCAN_THRESHOLD_MEDIUM = 10000
	HNSW_FULL_SCAN_THRESHOLD_LARGE  = 100000
	HNSW_FULL_SCAN_THRESHOLD_JUMBO  = 1000000
)
