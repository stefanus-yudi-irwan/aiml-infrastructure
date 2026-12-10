package milvus

type SparseIndexType string
type IndexType string
type DistanceType string
type DataFieldType string

const (
	SPARSE_INVERTED_INDEX SparseIndexType = "SPARSE_INVERTED_INDEX"
	SPARSE_WAND           SparseIndexType = "SPARSE_WAND"
)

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

const (
	COSINE    DistanceType = "COSINE"
	L2        DistanceType = "L2"
	IP        DistanceType = "IP"
	MANHATTAN DistanceType = "MANHATTAN"
)

const (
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
	IVFPQ_M_SMALL  = 4
	IVFPQ_M_MEDIUM = 8
	IVFPQ_M_LARGE  = 16
	IVFPQ_M_JUMBO  = 32
)

const (
	IVFPQ_NBITS_SMALL  = 4
	IVFPQ_NBITS_MEDIUM = 8
	IVFPQ_NBITS_LARGE  = 16
)

const (
	DISKANN_MAX_DEGREE_SMALL  = 16
	DISKANN_MAX_DEGREE_MEDIUM = 32
	DISKANN_MAX_DEGREE_LARGE  = 56
)

const (
	DISKANN_SEARCH_LIST_SMALL  = 32
	DISKANN_SEARCH_LIST_MEDIUM = 64
	DISKANN_SEARCH_LIST_LARGE  = 128
)
