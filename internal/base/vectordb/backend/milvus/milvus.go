package milvus

import (
	"aiml-infrastructure/internal/base/vectordb"
	"context"
	"encoding/json"
	"fmt"

	"github.com/milvus-io/milvus/client/v2/column"
	"github.com/milvus-io/milvus/client/v2/entity"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

type VectorDBConnector struct {
	client *milvusclient.Client
}

func NewVectorDBConnector(config *VectorDBConnectorConfig) (*VectorDBConnector, error) {
	client, err := milvusclient.New(context.Background(),
		&milvusclient.ClientConfig{
			Address: config.Address,
		})
	if err != nil {
		return nil, fmt.Errorf("failed to create milvus client: %w", err)
	}

	return &VectorDBConnector{
		client: client,
	}, nil
}

func (v *VectorDBConnector) error(err error, method string, params ...interface{}) error {
	return fmt.Errorf("VectorDBConnector.(%v)(%v) %w", method, params, err)
}

func (v *VectorDBConnector) Ping(ctx context.Context) error {
	_, err := v.client.GetServerVersion(ctx, milvusclient.NewGetServerVersionOption())
	if err != nil {
		return v.error(err, "Ping-001")
	}

	return nil
}

func (v *VectorDBConnector) CreateCollection(ctx context.Context, collectionConfig vectordb.ICollectionConfig) error {
	config, err := collectionConfigAssertion(collectionConfig)
	if err != nil {
		return v.error(err,
			"CreateCollection-001")
	}

	collectionOption, err := createCollectionOption(*config)
	if err != nil {
		return v.error(err,
			"CreateCollection-002",
			fmt.Sprintf("failed to create collection option for collection %q", config.Name))
	}

	if err := v.client.CreateCollection(ctx, collectionOption); err != nil {
		return v.error(err,
			"CreateCollection-003",
			fmt.Sprintf("failed to create collection %q", config.Name))
	}

	// create dense vector index
	for _, field := range config.DenseEmbeddingFields {
		if err := v.CreateDenseIndex(ctx, config.Name, field); err != nil {
			return v.error(err,
				"CreateCollection-004",
				fmt.Sprintf("failed to create dense vector index for collection %q and field %q", config.Name, field.Name))
		}
	}

	// create sparse vector index
	for _, field := range config.SparseEmbeddingFields {
		if err := v.CreateSparseIndex(ctx, config.Name, field); err != nil {
			return v.error(err,
				"CreateCollection-005",
				fmt.Sprintf("failed to create sparse vector index for collection %q and field %q", config.Name, field.Name))
		}
	}

	return nil
}

func (v *VectorDBConnector) IsCollectionExists(ctx context.Context, collection string) (bool, error) {
	result, err := v.client.HasCollection(ctx,
		milvusclient.NewHasCollectionOption(collection))
	if err != nil {
		return false, v.error(err,
			"IsCollectionExists-001",
			fmt.Sprintf("failed to check if collection %q exists", collection))
	}
	return result, nil
}

func (v *VectorDBConnector) FlushCollection(ctx context.Context, collection string) error {
	_, err := v.client.Delete(ctx,
		milvusclient.NewDeleteOption(collection).
			WithExpr(fmt.Sprintf(`%s != ""`, vectordb.IDColumnName)),
	)
	if err != nil {
		return v.error(err,
			"FlushCollection-001",
			fmt.Sprintf("failed to flush collection %q", collection),
		)
	}
	return nil
}

func (v *VectorDBConnector) DeleteCollection(ctx context.Context, collection string) error {
	err := v.client.DropCollection(ctx,
		milvusclient.NewDropCollectionOption(collection))
	if err != nil {
		return v.error(err,
			"DeleteCollection-001",
			fmt.Sprintf("failed to delete collection %q", collection))
	}
	return nil
}

func (v *VectorDBConnector) FlushAll(ctx context.Context) error {
	collections, err := v.client.ListCollections(ctx,
		milvusclient.NewListCollectionOption())
	if err != nil {
		return v.error(err, "FlushAll-001")
	}

	for _, collection := range collections {
		err := v.client.DropCollection(ctx,
			milvusclient.NewDropCollectionOption(collection))
		if err != nil {
			return v.error(err,
				"FlushAll-002",
				fmt.Sprintf("failed to drop collection %q", collection))
		}
	}
	return nil
}

func (v *VectorDBConnector) Upsert(ctx context.Context, collection string, data vectordb.Data) error {
	optionalColumns := make([]column.Column, 0)

	// add dense vector columns dynamically
	if len(data.DenseEmbeddings) > 0 {
		for name, embedding := range data.DenseEmbeddings {
			optionalColumns = append(optionalColumns,
				column.NewColumnFloatVector(
					string(name),
					len(embedding),
					[][]float32{embedding},
				),
			)
		}
	}

	// add sparse vector columns dynamically
	if len(data.SparseEmbeddings) > 0 {
		for name, embedding := range data.SparseEmbeddings {
			sparseEmbedding, err := toMilvusSparseEmbedding(embedding)
			if err != nil {
				return v.error(err,
					"Upsert-001",
					fmt.Sprintf("failed to convert sparse embedding for collection %q and field %q", collection, name))
			}
			optionalColumns = append(optionalColumns,
				column.NewColumnSparseVectors(
					string(name),
					[]entity.SparseEmbedding{sparseEmbedding},
				),
			)
		}
	}

	// add metadata
	if data.Metadata != nil {
		metadata, err := json.Marshal(data.Metadata)
		if err != nil {
			return v.error(err,
				"Upsert-002",
				fmt.Sprintf("failed to marshal metadata for collection %q", collection))
		}

		optionalColumns = append(optionalColumns,
			column.NewColumnJSONBytes(
				string(vectordb.MetadataColumnName),
				[][]byte{metadata},
			),
		)
	}

	// 5. Build the insert option and upsert.
	option := milvusclient.NewColumnBasedInsertOption(collection).
		WithVarcharColumn(string(vectordb.IDColumnName), []string{data.ID}).
		WithVarcharColumn(string(vectordb.DocumentIDColumnName), []string{data.DocumentID}).
		WithVarcharColumn(string(vectordb.ChunkIDColumnName), []string{data.ChunkID}).
		WithVarcharColumn(string(vectordb.ContentColumnName), []string{data.Content}).
		WithColumns(optionalColumns...).
		WithPartialUpdate(true)

	_, err := v.client.Upsert(ctx, option)
	if err != nil {
		return fmt.Errorf("failed to upsert data into collection %q: %w", collection, err)
	}

	return nil
}

func (v *VectorDBConnector) Delete(ctx context.Context, collection string, dataID string) error {
	_, err := v.client.Delete(ctx,
		milvusclient.NewDeleteOption(collection).
			WithExpr(fmt.Sprintf(`id == "%s"`, dataID)),
	)

	if err != nil {
		return v.error(err,
			"Delete-001",
			fmt.Sprintf("failed to delete entity %s from collection %s", dataID, collection))
	}
	return nil
}

func (v *VectorDBConnector) UpsertBatch(ctx context.Context, collection string, arrayData []vectordb.Data, batchNumber int) error {
	if batchNumber <= 0 {
		return v.error(fmt.Errorf("batch number must be greater than zero"),
			"UpsertBatch-001",
			"invalid batch number",
		)
	}

	for start := 0; start < len(arrayData); start += batchNumber {
		if err := ctx.Err(); err != nil {
			return v.error(err,
				"UpsertBatch-002",
				"context cancelled",
			)
		}

		end := min(start+batchNumber, len(arrayData))
		batch := arrayData[start:end]

		// Build batch columns.
		option, err := buildUpsertOption(collection, batch)
		if err != nil {
			return v.error(
				err,
				"UpsertBatch-003",
				fmt.Sprintf(
					"failed to build upsert option for collection %q, batch starting at index %d",
					collection, start,
				),
			)
		}

		// Execute batch upsert.
		_, err = v.client.Upsert(ctx, option)
		if err != nil {
			return v.error(
				err,
				"UpsertBatch-004",
				fmt.Sprintf("failed to upsert batch into collection %q, records [%d:%d]", collection, start, end),
			)
		}
	}

	return nil
}

func (v *VectorDBConnector) DeleteBatch(ctx context.Context, collection string, arrayID []string, batchNumber int) error {
	if batchNumber <= 0 {
		return v.error(
			fmt.Errorf("batch number must be greater than zero"),
			"DeleteBatch-001",
			"invalid batch number",
		)
	}

	if len(arrayID) == 0 {
		return nil
	}

	for start := 0; start < len(arrayID); start += batchNumber {
		if err := ctx.Err(); err != nil {
			return v.error(err,
				"DeleteBatch-002",
				"context cancelled",
			)
		}

		end := min(start+batchNumber, len(arrayID))
		batch := arrayID[start:end]

		option := milvusclient.NewDeleteOption(collection).
			WithStringIDs(
				string(vectordb.IDColumnName),
				batch,
			)

		_, err := v.client.Delete(ctx, option)
		if err != nil {
			return v.error(err,
				"DeleteBatch-003",
				fmt.Sprintf("failed to delete batch from collection %q, IDs [%d:%d]", collection, start, end),
			)
		}
	}

	return nil
}

func (v *VectorDBConnector) GetByID(ctx context.Context, collection string, dataID string) (vectordb.Data, error) {

	// 1. Build Get option using the VarChar primary key.
	option := milvusclient.NewQueryOption(collection).
		WithIDs(
			column.NewColumnVarChar(
				string(vectordb.IDColumnName),
				[]string{dataID},
			),
		).
		WithOutputFields("*")

	// 2. Retrieve data from Milvus.
	result, err := v.client.Get(ctx, option)
	if err != nil {
		return vectordb.Data{}, v.error(err,
			"GetByID-001",
			fmt.Sprintf("failed to retrieve data from collection %q with ID %q", collection, dataID),
		)
	}

	// 3. Check whether the record exists.
	if result.Len() == 0 {
		return vectordb.Data{}, v.error(
			fmt.Errorf("data with ID %q not found", dataID),
			"GetByID-002",
			"data not found",
		)
	}

	// 4. Initialize result.
	data := vectordb.Data{
		DenseEmbeddings:  make(map[vectordb.DenseEmbeddingName][]float32),
		SparseEmbeddings: make(map[vectordb.SparseEmbeddingName]vectordb.SparseEmbedding),
	}

	// 5. Retrieve required scalar fields.
	requiredFields := []struct {
		name   string
		target *string
	}{
		{string(vectordb.IDColumnName), &data.ID},
		{string(vectordb.DocumentIDColumnName), &data.DocumentID},
		{string(vectordb.ChunkIDColumnName), &data.ChunkID},
		{string(vectordb.ContentColumnName), &data.Content},
	}

	for _, field := range requiredFields {
		col := result.GetColumn(field.name)
		if col == nil {
			return vectordb.Data{}, v.error(
				fmt.Errorf("required field %q not found in Milvus result", field.name),
				"GetByID-003",
				"required field not found")
		}

		value, err := col.GetAsString(0)
		if err != nil {
			return vectordb.Data{}, v.error(
				fmt.Errorf("failed to retrieve field %q: %w", field.name, err),
				"GetByID-004",
				"failed to retrieve field")
		}

		*field.target = value
	}

	// 6. Iterate over all returned columns.
	for _, col := range result.Fields {
		if col == nil || col.Len() == 0 {
			continue
		}

		fieldName := col.Name()

		// Skip required scalar fields.
		switch fieldName {
		case string(vectordb.IDColumnName),
			string(vectordb.DocumentIDColumnName),
			string(vectordb.ChunkIDColumnName),
			string(vectordb.ContentColumnName):
			continue
		}

		// Skip nullable fields that contain no value.
		isNull, err := col.IsNull(0)
		if err != nil {
			return vectordb.Data{}, v.error(
				fmt.Errorf("failed to check null value for field %q: %w", fieldName, err),
				"GetByID-005",
				"failed to check null value",
			)
		}

		if isNull {
			continue
		}

		// 7. Convert fields based on Milvus data type.
		switch col.Type() {

		case entity.FieldTypeFloatVector:
			value, err := col.Get(0)
			if err != nil {
				return vectordb.Data{}, v.error(
					fmt.Errorf("failed to retrieve dense vector %q: %w", fieldName, err),
					"GetByID-006",
					"failed to retrieve dense vector",
				)
			}

			embedding, ok := value.(entity.FloatVector)
			if !ok {
				return vectordb.Data{}, v.error(
					fmt.Errorf("unexpected dense vector type for field %q: %T", fieldName, value),
					"GetByID-007",
					"unexpected dense vector type",
				)
			}

			data.DenseEmbeddings[vectordb.DenseEmbeddingName(fieldName)] = []float32(embedding)

		case entity.FieldTypeSparseVector:
			value, err := col.Get(0)
			if err != nil {
				return vectordb.Data{}, v.error(
					fmt.Errorf("failed to retrieve sparse vector %q: %w", fieldName, err),
					"GetByID-008",
					"failed to retrieve sparse vector",
				)
			}

			sparseVector, ok := value.(entity.SparseEmbedding)
			if !ok {
				return vectordb.Data{}, v.error(
					fmt.Errorf("unexpected sparse vector type for field %q: %T", fieldName, value),
					"GetByID-009",
					"unexpected sparse vector type",
				)
			}

			indices := make([]uint32, 0, sparseVector.Len())
			values := make([]float32, 0, sparseVector.Len())

			for i := 0; i < sparseVector.Len(); i++ {
				index, vectorValue, exists := sparseVector.Get(i)
				if !exists {
					continue
				}

				indices = append(indices, index)
				values = append(values, vectorValue)
			}

			data.SparseEmbeddings[vectordb.SparseEmbeddingName(fieldName)] = vectordb.SparseEmbedding{
				Indices: indices,
				Values:  values,
				Length:  uint32(sparseVector.Len()),
			}

		case entity.FieldTypeJSON:
			value, err := col.Get(0)
			if err != nil {
				return vectordb.Data{}, v.error(
					fmt.Errorf("failed to retrieve metadata: %w", err),
					"GetByID-010",
					"failed to retrieve metadata",
				)
			}

			metadataBytes, ok := value.([]byte)
			if !ok {
				return vectordb.Data{}, v.error(
					fmt.Errorf("unexpected metadata type: %T", value),
					"GetByID-011",
					"unexpected metadata type",
				)
			}

			var metadata map[string]interface{}
			if err := json.Unmarshal(metadataBytes, &metadata); err != nil {
				return vectordb.Data{}, v.error(
					fmt.Errorf("failed to unmarshal metadata: %w", err),
					"GetByID-012",
					"failed to unmarshal metadata",
				)
			}

			vectordb.NormalizeMetadata(metadata)

			data.Metadata = metadata
		}
	}

	return data, nil
}

func (v *VectorDBConnector) CountVector(ctx context.Context, collection string) (int, error) {

	result, err := v.client.Query(ctx,
		milvusclient.NewQueryOption(collection).
			WithFilter("").
			WithOutputFields("count(*)").
			WithConsistencyLevel(entity.ClStrong),
	)
	if err != nil {
		return 0, v.error(err,
			"CountVector-001",
			fmt.Sprintf("failed to count vectors in collection: %s", collection),
		)
	}

	countColumn := result.GetColumn("count(*)")
	if countColumn == nil {
		return 0, v.error(err,
			"CountVector-002",
			fmt.Sprintf("count(*) column not found in query result for collection: %q", collection),
		)
	}

	if countColumn.Len() == 0 {
		return 0, v.error(err,
			"CountVector-003",
			fmt.Sprintf("count(*) returned no result for collection: %q", collection),
		)
	}

	count, err := countColumn.GetAsInt64(0)
	if err != nil {
		return 0, v.error(err,
			"CountVector-004",
			fmt.Sprintf("failed to extract count(*) for collection :%q", collection),
		)
	}

	return int(count), nil
}

func (v *VectorDBConnector) IsKeyExists(ctx context.Context, collection string, dataID string) (bool, error) {
	result, err := v.client.Query(
		ctx,
		milvusclient.NewQueryOption(collection).
			WithFilter(fmt.Sprintf("id == %q", dataID)).
			WithOutputFields("id").
			WithLimit(1),
	)
	if err != nil {
		return false, err
	}

	field := result.GetColumn("id")
	if field == nil {
		return false, nil
	}

	return field.Len() > 0, nil
}

func (v *VectorDBConnector) Close() error {
	err := v.client.Close(context.Background())
	if err != nil {
		return v.error(err,
			"Close-001",
			"error to close connection")
	}
	return nil
}

// method outside of the VectorDBConnector interface

func (v *VectorDBConnector) LoadCollection(ctx context.Context, collection string) error {
	task, err := v.client.LoadCollection(ctx,
		milvusclient.NewLoadCollectionOption(collection))
	if err != nil {
		return v.error(err,
			"LoadCollection-001",
			fmt.Sprintf("failed to load collection %q", collection))
	}

	if err := task.Await(ctx); err != nil {
		return v.error(err,
			"LoadCollection-002",
			fmt.Sprintf("failed to load collection %q", collection))
	}

	return nil
}

func (v *VectorDBConnector) ReleaseCollection(ctx context.Context, collection string) error {
	err := v.client.ReleaseCollection(ctx,
		milvusclient.NewReleaseCollectionOption(collection))
	if err != nil {
		return v.error(err,
			"ReleaseCollection-001",
			fmt.Sprintf("failed to release collection %q", collection))
	}
	return nil
}

func (v *VectorDBConnector) CreateDenseIndex(ctx context.Context, collectionName string, config *DenseEmbeddingFieldConfig) error {
	denseIndex, err := createDenseIndex(config)
	if err != nil {
		return v.error(
			err,
			"CreateDenseIndex-001",
			fmt.Sprintf(
				"failed to configure index for collection %q and field %q",
				collectionName,
				config.Name,
			),
		)
	}

	task, err := v.client.CreateIndex(ctx,
		milvusclient.NewCreateIndexOption(collectionName,
			string(config.Name),
			denseIndex,
		).WithIndexName(
			fmt.Sprintf("%s_%s_%s_index",
				collectionName,
				config.Name,
				config.Index,
			),
		),
	)

	if err != nil {
		return v.error(err,
			"CreateDenseIndex-002",
			fmt.Sprintf(
				"failed to create index for collection %q and field %q",
				collectionName,
				config.Name,
			),
		)
	}

	if err := task.Await(ctx); err != nil {
		return v.error(err,
			"CreateDenseIndex-003",
			fmt.Sprintf(
				"failed to build index for collection %q and field %q",
				collectionName,
				config.Name,
			),
		)
	}

	return nil
}

func (v *VectorDBConnector) CreateSparseIndex(ctx context.Context, collectionName string, config *SparseEmbeddingFieldConfig) error {

	sparseIndex, err := createSparseIndex(config)
	if err != nil {
		return v.error(err,
			"CreateSparseIndex-001",
			fmt.Sprintf(
				"failed to configure sparse index for collection %q and field %q",
				collectionName,
				config.Name,
			),
		)
	}

	task, err := v.client.CreateIndex(ctx,
		milvusclient.NewCreateIndexOption(collectionName,
			string(config.Name),
			sparseIndex,
		).WithIndexName(
			fmt.Sprintf("%s_%s_%s_index",
				collectionName,
				config.Name,
				config.Index,
			),
		),
	)

	if err != nil {
		return v.error(err,
			"CreateSparseIndex-002",
			fmt.Sprintf(
				"failed to create sparse index for collection %q and field %q",
				collectionName,
				config.Name,
			),
		)
	}

	if err := task.Await(ctx); err != nil {
		return v.error(err,
			"CreateSparseIndex-003",
			fmt.Sprintf(
				"failed to build sparse index for collection %q and field %q",
				collectionName,
				config.Name,
			),
		)
	}

	return nil
}
