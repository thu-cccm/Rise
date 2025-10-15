package schema

import (
	"nova/internal/biz"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// InferenceVersion holds the schema definition for the InferenceVersion entity.
type InferenceVersion struct {
	ent.Schema
}

// Fields of the InferenceVersion.
func (InferenceVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.Int64("version").
			Default(0),
		field.Int64("inference_id"),

		field.Text("values").
			NotEmpty(),

		field.Bool("is_deleted").
			Default(false),

		field.Int64("flavor_id"),
		field.UUID("flavor_uuid", uuid.UUID{}),
		field.Int64("image_id"),
		field.UUID("image_uuid", uuid.UUID{}),

		field.Int64("model_id"),
		field.UUID("model_uuid", uuid.UUID{}),

		field.String("auth_scope").
			Default(""),
		field.JSON("auth_workspace_users", []*biz.WorkspaceUser{}).
			Default([]*biz.WorkspaceUser{}),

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

// Edges of the InferenceVersion.
func (InferenceVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("flavor", Flavor.Type).
			Ref("inference_versions").
			Required().
			Field("flavor_id").
			Unique(),
		edge.From("image", Image.Type).
			Ref("inference_versions").
			Required().
			Field("image_id").
			Unique(),
		edge.To("data_storages", DataStorage.Type),
		edge.From("inference", Inference.Type).
			Ref("inference_versions").
			Required().
			Field("inference_id").
			Unique(),
		edge.To("current_inference", Inference.Type).
			Unique(),
		edge.From("model", Model.Type).
			Ref("inference_versions").
			Required().
			Field("model_id").
			Unique(),
	}
}
