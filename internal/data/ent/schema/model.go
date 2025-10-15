package schema

import (
	"time"

	"nova/internal/biz"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Model struct {
	ent.Schema
}

func (Model) Fields() []ent.Field {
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
		field.String("description").
			Default(""),
		field.String("manufacturer").
			NotEmpty(),
		field.Time("release_time"),
		field.Int64("context_length").
			Default(0),
		field.Int64("max_output_tokens").
			Default(0),
		field.Int64("parameters").
			Default(0),
		field.String("data_type").
			Default(""),
		field.JSON("configuration", biz.ModelConfiguration{}),
		field.String("path").
			NotEmpty(),
		field.String("type").
			NotEmpty(),
		field.String("workspace_name").
			Default(""),
		field.String("project_name").
			Default(""),
		field.Int32("level").
			Default(10),
		field.JSON("envs", []*biz.KeyValue{}),
		field.JSON("infer_engine_and_args_list", []biz.InferEngineAndArgs{}),
		field.Int32("port").
			Default(8000),
		field.Bool("deployed_change_enabled").
			Default(true),
		field.Bool("is_enabled").
			Default(true),
		field.Bool("is_deleted").
			Default(false),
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

func (Model) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("labels", Label.Type),
		edge.To("inference_versions", InferenceVersion.Type),
	}
}
