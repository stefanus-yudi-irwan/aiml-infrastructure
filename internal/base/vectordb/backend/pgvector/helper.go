package pgvector

import (
	"aiml-infrastructure/internal/base/vectordb"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

func createCollectionQuery(collectionConfig CollectionConfig) (string, error) {

	collectionName := strings.Split(collectionConfig.CollectionName, ".")

	schemaName := pgx.Identifier{collectionName[0]}.Sanitize()
	tableName := pgx.Identifier{collectionName[0], collectionName[1]}.Sanitize()

	var query strings.Builder
	fmt.Fprintf(&query, `CREATE SCHEMA IF NOT EXISTS %s;`, schemaName)

	var columns []string

	// Add regular datafields
	for _, field := range collectionConfig.DataFields {
		columnType, err := toPostgresDataType(field)
		if err != nil {
			return "", err
		}

		column := fmt.Sprintf(
			"%s %s",
			pgx.Identifier{field.Name}.Sanitize(),
			columnType,
		)

		if field.PrimaryKey {
			column += " PRIMARY KEY"
		}

		columns = append(columns, column)
	}

	// Add vector embedding fields
	for _, field := range collectionConfig.DenseEmbeddingFields {
		columnName := pgx.Identifier{fmt.Sprintf("%s_%s",
			vectordb.DenseEmbeddingsColumnName, field.Name)}.Sanitize()

		columns = append(columns, fmt.Sprintf(
			"%s vector(%d)", columnName, field.Dimension))
	}

	// Add sparse embedding fields
	for _, field := range collectionConfig.SparseEmbeddingFields {
		columnName := pgx.Identifier{fmt.Sprintf("%s_%s",
			vectordb.SparseEmbeddingsColumnName, field.Name)}.Sanitize()
		columns = append(columns, fmt.Sprintf(
			"%s sparsevec(%d)", columnName, field.Dimension))
	}

	fmt.Fprintf(&query, `CREATE TABLE IF NOT EXISTS %s (%s);`,
		tableName,
		strings.Join(columns, ",\n	"),
	)

	// Create one vector index for each embedding field.
	for _, field := range collectionConfig.DenseEmbeddingFields {
		operatorClass, err := toPgvectorDenseDistance(field.Distance)
		if err != nil {
			return "", fmt.Errorf("embedding field %q: %w",
				field.Name, err)
		}

		indexName := pgx.Identifier{collectionName[1] + "_" + string(field.Name) + "_" + strings.ToLower(string(field.Index)) + "_idx"}.Sanitize()

		switch field.Index {
		case HNSW:
			fmt.Fprintf(
				&query,
				`
				CREATE INDEX IF NOT EXISTS %s
				ON %s
				USING hnsw (%s %s)
				WITH (m = %d, ef_construction = %d);
				`,
				indexName,
				tableName,
				pgx.Identifier{fmt.Sprintf("%s_%s", vectordb.DenseEmbeddingsColumnName, field.Name)}.Sanitize(),
				operatorClass,
				field.HNSW.M,
				field.HNSW.EFConstruction,
			)

		case IVFFLAT:
			if field.Distance == MANHATTAN {
				return "", fmt.Errorf(
					"ivfflat does not support distance %q",
					field.Distance,
				)
			}

			fmt.Fprintf(
				&query,
				`
				CREATE INDEX IF NOT EXISTS %s
				ON %s
				USING ivfflat (%s %s)
				WITH (lists = %d);
				`,
				indexName,
				tableName,
				pgx.Identifier{fmt.Sprintf("%s_%s", vectordb.SparseEmbeddingsColumnName, field.Name)}.Sanitize(),
				operatorClass,
				field.IVF.IVFFlatLists,
			)

		default:
			return "", fmt.Errorf(
				"unsupported pgvector index type: %s",
				field.Index,
			)
		}
	}

	// Create one HNSW index for each sparse embedding field.
	for _, field := range collectionConfig.SparseEmbeddingFields {
		operatorClass, err := toPgvectorSparseDistance(field.Distance)
		if err != nil {
			return "", fmt.Errorf("sparse embedding field %q:%q", field.Name, err)
		}

		columnName := pgx.Identifier{fmt.Sprintf("%s_%s", vectordb.SparseEmbeddingsColumnName, field.Name)}.Sanitize()
		indexName := pgx.Identifier{collectionName[1] + "_" + string(field.Name) + "_hnsw_idx"}.Sanitize()

		fmt.Fprintf(&query,
			`
			CREATE INDEX IF NOT EXISTS %s
			ON %s
			USING hnsw (%s %s)
			WITH (m = %d, ef_construction = %d);
			`,
			indexName,
			tableName,
			columnName,
			operatorClass,
			field.HNSW.M,
			field.HNSW.EFConstruction,
		)
	}

	return query.String(), nil
}

func toPostgresDataType(field *DataFieldConfig) (string, error) {
	switch strings.ToLower(field.DataType) {
	case vectordb.DataTypeUUID:
		return "UUID", nil
	case vectordb.DataTypeText:
		return "TEXT", nil
	case vectordb.DataTypeVarchar:
		if field.MaxLength <= 0 {
			return "", fmt.Errorf(
				"field %q: varchar requires a positive max length",
				field.Name,
			)
		}
		return fmt.Sprintf("VARCHAR(%d)", field.MaxLength), nil
	case vectordb.DataTypeInteger:
		return "INTEGER", nil
	case vectordb.DataTypeBigInteger:
		return "BIGINT", nil
	case vectordb.DataTypeFloat:
		return "REAL", nil
	case vectordb.DataTypeDouble:
		return "DOUBLE PRECISION", nil
	case vectordb.DataTypeBoolean:
		return "BOOLEAN", nil
	case vectordb.DataTypeJSON:
		return "JSONB", nil
	case vectordb.DataTypeTimestamp:
		return "TIMESTAMP", nil
	case vectordb.DataTypeTimestampz:
		return "TIMESTAMPTZ", nil
	default:
		return "", fmt.Errorf(
			"unsupported PostgreSQL data type %q for field %q",
			field.DataType,
			field.Name,
		)
	}
}

func toPgvectorDenseDistance(distance DistanceType) (string, error) {
	switch distance {
	case COSINE:
		return "vector_cosine_ops", nil
	case L2:
		return "vector_l2_ops", nil
	case IP:
		return "vector_ip_ops", nil
	case MANHATTAN:
		return "vector_l1_ops", nil
	default:
		return "", fmt.Errorf(
			"unsupported distance type: %s",
			distance,
		)
	}
}

func toPgvectorSparseDistance(distance DistanceType) (string, error) {
	switch distance {
	case COSINE:
		return "sparsevec_cosine_ops", nil
	case L2:
		return "sparsevec_l2_ops", nil
	case IP:
		return "sparsevec_ip_ops", nil
	case MANHATTAN:
		return "sparsevec_l1_ops", nil
	default:
		return "", fmt.Errorf(
			"unsupported distance type: %s",
			distance,
		)
	}
}

func NormalizeVector(vector []float32) []float32 {
	var normValue float32
	for _, value := range vector {
		normValue += value * value
	}
	normValue = float32(math.Sqrt(float64(normValue)))

	normVector := make([]float32, len(vector))
	for index, value := range vector {
		normVector[index] = value / normValue
	}

	return normVector
}

func CosineSimilarity(a, b []float32) (float32, error) {
	if len(a) != len(b) {
		return 0, errors.New("vectors must have the same dimension")
	}

	if len(a) == 0 {
		return 0, errors.New("vectors must not be empty")
	}

	var dotProduct float32
	var normA float32
	var normB float32

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0, errors.New("cosine similarity is undefined for zero vectors")
	}

	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB)))), nil
}

func convertToPgvectorSparse(embedding vectordb.SparseEmbedding) (string, error) {
	// validate for pgvector sparse embedding require length
	if embedding.Length <= 0 {
		return "", errors.New("length of sparse embedding cannot be zero")
	}
	// Example assumes the indices are already 1-based.
	var builder strings.Builder
	builder.WriteString("{")
	for i, index := range embedding.Indices {
		if i > 0 {
			builder.WriteString(",")
		}

		pgVectorIndex := index + 1
		builder.WriteString(
			fmt.Sprintf("%d:%g",
				pgVectorIndex,
				embedding.Values[i]),
		)
	}
	builder.WriteString("}")

	sparseVec := fmt.Sprintf("%s/%d",
		builder.String(), embedding.Length)
	return sparseVec, nil
}

func convertFromPgvectorSparse(sparseVec string) (vectordb.SparseEmbedding, error) {
	parts := strings.Split(sparseVec, "/")
	if len(parts) != 2 {
		return vectordb.SparseEmbedding{}, errors.New("invalid sparse vector format")
	}

	length, err := strconv.Atoi(parts[1])
	if err != nil {
		return vectordb.SparseEmbedding{}, fmt.Errorf("invalid length in sparse vector: %v", err)
	}

	indicesAndValues := strings.Trim(parts[0], "{}")
	if indicesAndValues == "" {
		return vectordb.SparseEmbedding{
			Length:  uint32(length),
			Indices: []uint32{},
			Values:  []float32{},
		}, nil
	}

	pairs := strings.Split(indicesAndValues, ",")
	indices := make([]uint32, len(pairs))
	values := make([]float32, len(pairs))

	for i, pair := range pairs {
		subParts := strings.Split(pair, ":")
		if len(subParts) != 2 {
			return vectordb.SparseEmbedding{}, errors.New("invalid index:value pair in sparse vector")
		}

		index, err := strconv.Atoi(subParts[0])
		if err != nil {
			return vectordb.SparseEmbedding{}, fmt.Errorf("invalid index in sparse vector: %v", err)
		}
		indices[i] = uint32(index - 1) // Convert back to 0-based index

		value, err := strconv.ParseFloat(subParts[1], 32)
		if err != nil {
			return vectordb.SparseEmbedding{}, fmt.Errorf("invalid value in sparse vector: %v", err)
		}
		values[i] = float32(value)
	}

	return vectordb.SparseEmbedding{
		Length:  uint32(length),
		Indices: indices,
		Values:  values,
	}, nil
}

func normalizeMetadata(metadata map[string]interface{}) {
	for key, value := range metadata {
		items, ok := value.([]interface{})
		if !ok {
			continue
		}

		if values, ok := toTypedSlice[string](items); ok {
			metadata[key] = values
		} else if values, ok := toTypedSlice[bool](items); ok {
			metadata[key] = values
		} else if values, ok := toTypedSlice[float64](items); ok {
			metadata[key] = values
		}
	}
}

func toTypedSlice[T any](items []interface{}) ([]T, bool) {
	result := make([]T, len(items))

	for index, item := range items {
		value, ok := item.(T)
		if !ok {
			return nil, false
		}
		result[index] = value
	}

	return result, true
}
