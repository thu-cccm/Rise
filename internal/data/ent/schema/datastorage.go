package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	coreV1 "k8s.io/api/core/v1"
	"rise.io/novanotebook/api/v1alpha1"
)

// DataStorage holds the schema definition for the DataStorage entity.
type DataStorage struct {
	ent.Schema
}

// Fields of the DataStorage.
func (DataStorage) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("name").
			NotEmpty(),
		field.String("alias_name").
			NotEmpty(),
		field.String("path").
			NotEmpty(),
		field.String("scope").
			NotEmpty(),
		field.String("storage_type").
			NotEmpty(),
		field.Int64("storage_engine_id").
			Optional(),
		field.String("creator").
			NotEmpty(),
		field.String("workspace_name").
			Optional(),
		field.String("namespace").
			Optional(),
		field.String("storage_class_name").
			Optional(),
		field.JSON("access_modes", []coreV1.PersistentVolumeAccessMode{}),
		field.JSON("match_labels", []v1alpha1.Label{}),
		field.Bool("read_only").
			Default(false),
		field.String("remote_path").
			Optional(),
		field.String("size").
			NotEmpty(),
		field.String("mode").
			NotEmpty(),
		field.Bool("is_deleted").
			Default(false),
		field.Bool("is_enabled").
			Default(true),
		field.Bool("is_system").
			Default(true),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			SchemaType(map[string]string{
				dialect.MySQL:    "datetime",
				dialect.Postgres: "time with time zone",
			}),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			SchemaType(map[string]string{
				dialect.MySQL:    "datetime",
				dialect.Postgres: "time with time zone",
			}),
	}
}

// Edges of the DataStorage.
func (DataStorage) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("instances", Instance.Type).
			Ref("data_storages"),
		edge.From("storage_engine", StorageEngine.Type).
			Ref("data_storages").
			Field("storage_engine_id").
			Unique(),
		edge.From("training_jobs", TrainingJob.Type).
			Ref("data_storages"),
		edge.From("inference_versions", InferenceVersion.Type).
			Ref("data_storages"),
		edge.From("sftpusers", SftpUser.Type).
			Ref("data_storages"),
	}
}
