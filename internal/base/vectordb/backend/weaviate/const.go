package weaviate

type IndexType string
type DistanceType string
type DataFieldType string

var RegisteredIndexType = map[IndexType]struct{}{
	HNSW:    {},
	FLAT:    {},
	DYNAMIC: {},
	HFRESH:  {},
}

var RegisteredDistanceType = map[DistanceType]struct{}{
	COSINE:    {},
	L2:        {},
	IP:        {},
	HAMMING:   {},
	MANHATTAN: {},
}

const (
	HNSW    IndexType = "HNSW"
	FLAT    IndexType = "FLAT"
	DYNAMIC IndexType = "DYNAMIC"
	HFRESH  IndexType = "HFRESH"
)

const (
	COSINE    DistanceType = "COSINE"
	IP        DistanceType = "DOT"
	L2        DistanceType = "L2"
	HAMMING   DistanceType = "HAMMING"
	MANHATTAN DistanceType = "MANHATTAN"
)

const (
	DataFieldFloat      DataFieldType = "float"
	DataFieldFloatArray DataFieldType = "[]float"
	DataFieldBool       DataFieldType = "bool"
	DataFieldBoolArray  DataFieldType = "[]bool"
	DataFieldText       DataFieldType = "text"
	DataFieldTextArray  DataFieldType = "[]text"
	DataFieldObject     DataFieldType = "object"
)

const (
	HNSW_EF_RUNTIME_SMALL  = 100
	HNSW_EF_RUNTIME_MEDIUM = 200
	HNSW_EF_RUNTIME_LARGE  = 300
	HNSW_EF_RUNTIME_JUMBO  = 400
)

const (
	HNSW_EF_CONSTRUCTION_SMALL  = 100
	HNSW_EF_CONSTRUCTION_MEDIUM = 200
	HNSW_EF_CONSTRUCTION_LARGE  = 300
	HNSW_EF_CONSTRUCTION_JUMBO  = 400
)

const (
	HNSW_M_SMALL  = 8
	HNSW_M_MEDIUM = 16
	HNSW_M_LARGE  = 32
	HNSW_M_JUMBO  = 64
)
