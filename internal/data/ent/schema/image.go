package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Image holds the schema definition for the Image entity.
type Image struct {
	ent.Schema
}

// Fields of the Image.
func (Image) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("name").
			NotEmpty(),
		field.String("category").
			NotEmpty(),
		field.Int64("registry_id"),
		field.Int64("repository_id"),
		field.String("artifact").
			NotEmpty(),
		field.String("type").
			NotEmpty(),
		field.Other("arch", StringList{}).
			SchemaType(map[string]string{
				dialect.Postgres: "varchar(255)",
			}).Default(StringList{}),
		field.Bool("train_enabled").
			Default(false),
		field.Int64("size").
			Default(0),
		field.String("detail").
			Optional(),
		field.String("creator").
			Default(""),
		field.String("workspace_name").
			Optional(),
		field.String("namespace").
			Optional(),
		field.Bool("is_deleted").
			Default(false),
		field.Bool("is_enabled").
			Default(true),
		field.Bool("is_synced").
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
		field.Time("synced_at").
			Default(time.Now).
			SchemaType(map[string]string{
				dialect.MySQL:    "datetime",
				dialect.Postgres: "time with time zone",
			}),
	}
}

// Edges of the Image.
func (Image) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("registry", Registry.Type).
			Ref("images").
			Required().
			Field("registry_id").
			Unique(),
		edge.From("repository", Repository.Type).
			Ref("images").
			Required().
			Field("repository_id").
			Unique(),
		edge.To("instances", Instance.Type),
		edge.To("training_jobs", TrainingJob.Type),
		edge.To("labels", Label.Type),
		edge.To("inference_versions", InferenceVersion.Type),
	}
}
