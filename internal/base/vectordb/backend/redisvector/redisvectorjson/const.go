package redisvectorjson

type IndexType string
type DistanceType string
type VectorType string
type FieldType string

var RegisteredIndexType = map[IndexType]struct{}{
	HNSW: {},
	FLAT: {},
}

var RegisteredDistanceType = map[DistanceType]struct{}{
	COSINE: {},
	L2:     {},
	IP:     {},
}

var RegisteredVectorType = map[VectorType]struct{}{
	VECTOR_FLOAT32: {},
	VECTOR_FLOAT64: {},
}

const (
	HNSW IndexType = "HNSW"
	FLAT IndexType = "FLAT"
)

const (
	COSINE DistanceType = "COSINE"
	L2     DistanceType = "L2"
	IP     DistanceType = "IP"
)

const (
	VECTOR_FLOAT32 VectorType = "FLOAT32"
	VECTOR_FLOAT64 VectorType = "FLOAT64"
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
	HNSW_EF_RUNTIME_SMALL  = 10
	HNSW_EF_RUNTIME_MEDIUM = 20
	HNSW_EF_RUNTIME_LARGE  = 50
	HNSW_EF_RUNTIME_JUMBO  = 100
)

const (
	FieldTypeVector  FieldType = "VECTOR"
	FieldTypeTag     FieldType = "TAG"
	FieldTypeText    FieldType = "TEXT"
	FieldTypeNumeric FieldType = "NUMERIC"
	FieldTypeGeo     FieldType = "GEO"
)
