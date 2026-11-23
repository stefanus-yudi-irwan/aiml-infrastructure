package milvus

import (
	"context"
	"fmt"

	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

type milvusData struct {
	ID       string    `milvus:"name:id;PRIMARY_KEY"`
	Vector   []float32 `milvus:"name:vector;DIM:128"`
	Metadata []byte    `milvus:"name:metadata"`
}
type VectorDBConnector struct {
	client *milvusclient.Client
}

func NewVectorDBConnector(config VectorDBConnectorConfig) (*VectorDBConnector, error) {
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

func (v *VectorDBConnector) CreateCollection(ctx context.Context, config CollectionConfig) error {
	collectionOption, err := createCollectionOption(config)
	if err != nil {
		return v.error(err,
			"CreateCollection-001",
			fmt.Sprintf("failed to create collection option for collection %q", config.Name))
	}

	if err := v.client.CreateCollection(ctx, collectionOption); err != nil {
		return v.error(err,
			"CreateCollection-002",
			fmt.Sprintf("failed to create collection %q", config.Name))
	}

	// create dense vector index
	for _, field := range config.DenseEmbeddingFields {
		if err := v.CreateDenseIndex(ctx, config.Name, field); err != nil {
			return v.error(err,
				"CreateCollection-003",
				fmt.Sprintf("failed to create dense vector index for collection %q and field %q", config.Name, field.Name))
		}
	}

	// create sparse vector index
	for _, field := range config.SparseEmbeddingFields {
		if err := v.CreateSparseIndex(ctx, config.Name, field); err != nil {
			return v.error(err,
				"CreateCollection-004",
				fmt.Sprintf("failed to create sparse vector index for collection %q and field %q", config.Name, field.Name))
		}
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

func (v *VectorDBConnector) LoadCollection(ctx context.Context, name string) error {
	task, err := v.client.LoadCollection(ctx,
		milvusclient.NewLoadCollectionOption(name))
	if err != nil {
		return v.error(err,
			"LoadCollection-001",
			fmt.Sprintf("failed to load collection %q", name))
	}

	if err := task.Await(ctx); err != nil {
		return v.error(err,
			"LoadCollection-002",
			fmt.Sprintf("failed to load collection %q", name))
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
	flushOption := milvusclient.NewFlushOption(collection)

	task, err := v.client.Flush(ctx, flushOption)
	if err != nil {
		return v.error(
			err,
			"FlushCollection-001",
			fmt.Sprintf("failed to flush collection %q", collection),
		)
	}

	if err := task.Await(ctx); err != nil {
		return v.error(
			err,
			"FlushCollection-002",
			fmt.Sprintf("failed to await flush operation for collection %q", collection),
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

// func (v *VectorDBConnector) Upsert(ctx context.Context, collection string, data vectordb.Data) error {
// 	row := map[string]interface{}{
// 		"id":       data.ID,
// 		"vector":   data.Embedding,
// 		"metadata": data.Metadata,
// 	}

// 	_, err := v.client.Insert(ctx, milvusclient.NewRowBasedInsertOption(collection, row))
// 	if err != nil {
// 		return v.error(err, "Upsert-001", fmt.Sprintf("failed to upsert data into collection %q", collection))
// 	}
// 	return nil
// }

// func (v *VectorDBConnector) Delete(ctx context.Context, collection string, dataID string) error {
// 	_, err := v.client.Delete(ctx,
// 		milvusclient.NewDeleteOption(collection).
// 			WithExpr(fmt.Sprintf(`id == "%s"`, dataID)),
// 	)

// 	if err != nil {
// 		return v.error(err,
// 			"Delete-001",
// 			fmt.Sprintf("failed to delete entity %s from collection %s", dataID, collection))
// 	}
// 	return nil
// }

// func (v *VectorDBConnector) UpsertBatch(ctx context.Context, collection string, arrayData []vectordb.Data, batchNumber int) error {
// 	return nil
// }

// func (v *VectorDBConnector) DeleteBatch(ctx context.Context, collection string, arrayID []string, batchNumber int) error {
// 	return nil
// }

// func (v *VectorDBConnector) GetByID(ctx context.Context, collection string, dataID string) (vectordb.Data, error) {
// 	queryResult, err := v.client.Query(ctx,
// 		milvusclient.NewQueryOption(collection).
// 			WithFilter(fmt.Sprintf(`id == "%s"`, dataID)).
// 			WithOutputFields("*"),
// 	)
// 	if err != nil {
// 		return vectordb.Data{}, v.error(err, "GetByID-001", fmt.Sprintf("failed to query entity %q from collection %q", dataID, collection))
// 	}

// 	if queryResult.Len() == 0 {
// 		return vectordb.Data{}, v.error(nil, "GetByID-002", fmt.Sprintf("entity %q not found in collection %q", dataID, collection))
// 	}

// 	var rows []*milvusData
// 	if err := queryResult.Unmarshal(&rows); err != nil {
// 		return vectordb.Data{}, v.error(err, "GetByID-003", fmt.Sprintf("failed to unmarshal query result for entity %q from collection %q", dataID, collection))
// 	}

// 	if len(rows) == 0 {
// 		return vectordb.Data{}, v.error(nil, "GetByID-004", fmt.Sprintf("entity %q not found in collection %q", dataID, collection))
// 	}

// 	var metadata map[string]interface{}

// 	if err := json.Unmarshal(rows[0].Metadata, &metadata); err != nil {
// 		return vectordb.Data{}, v.error(err, "GetByID-005", fmt.Sprintf("failed to unmarshal metadata for entity %q", dataID))
// 	}

// 	return vectordb.Data{
// 		ID:        rows[0].ID,
// 		Embedding: rows[0].Vector,
// 		Metadata:  metadata,
// 	}, nil
// }

func (v *VectorDBConnector) CountVector(ctx context.Context, collection string) (int, error) {

	result, err := v.client.Query(ctx,
		milvusclient.NewQueryOption(collection).
			WithFilter("").
			WithOutputFields("count(*)"),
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

func (v *VectorDBConnector) Close(ctx context.Context) error {
	err := v.client.Close(ctx)
	if err != nil {
		return v.error(err,
			"Close-001",
			"error to close connection")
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
