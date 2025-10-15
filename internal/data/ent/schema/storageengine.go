package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type StorageEngine struct {
	ent.Schema
}

func (StorageEngine) Fields() []ent.Field {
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
		field.String("scope").
			NotEmpty(),
		field.String("storage_type").
			NotEmpty(),
		field.String("remote_server").
			NotEmpty(),
		field.String("storage_class_name").
			NotEmpty(),
		field.String("creator").
			NotEmpty(),
		field.String("workspace_name").
			Optional(),
		field.String("namespace").
			Optional(),
		field.Bool("is_deleted").
			Default(false),
		field.Bool("is_enabled").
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

func (StorageEngine) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("data_storages", DataStorage.Type),
	}
}
