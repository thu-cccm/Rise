package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Repository holds the schema definition for the Repository entity.
type Repository struct {
	ent.Schema
}

// Fields of the Repository.
func (Repository) Fields() []ent.Field {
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
		field.String("category").
			NotEmpty(),
		field.Int64("registry_id"),
		field.Int64("secret_id"),
		field.String("description").
			Default(""),
		field.String("type").
			NotEmpty(),
		field.String("creator").
			Default(""),
		field.String("workspace_name").Optional(),
		field.String("namespace").Optional(),
		field.Bool("is_deleted").
			Default(false),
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

// Edges of the Repository.
func (Repository) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("registry", Registry.Type).
			Ref("repositories").
			Required().
			Field("registry_id").
			Unique(),
		edge.To("images", Image.Type),
		edge.From("secret", Secret.Type).
			Ref("repositories").
			Required().
			Field("secret_id").
			Unique(),
	}
}
