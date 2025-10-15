package schema

import (
	"time"

	"nova/internal/constant"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Inference holds the schema definition for the Inference entity.
type Inference struct {
	ent.Schema
}

// Fields of the Inference.
func (Inference) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),

		field.String("task_name").
			NotEmpty(),
		field.String("name").
			NotEmpty(),
		field.String("creator").
			NotEmpty(),
		field.String("workspace_name").
			NotEmpty(),
		field.String("namespace").
			NotEmpty(),

		field.Int64("current_inference_version_id").
			Default(0),

		field.Bool("is_deleted").
			Default(false),
		field.String("status").
			GoType(constant.PodStatus("")).
			NotEmpty(),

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

// Edges of the Inference.
func (Inference) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("current_inference_version", InferenceVersion.Type).
			Ref("current_inference").
			Required().
			Field("current_inference_version_id").
			Unique(),
		edge.To("inference_versions", InferenceVersion.Type),
	}
}
