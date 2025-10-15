package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
)

// StatusCondition holds the schema definition for the StatusCondition entity.
type StatusCondition struct {
	ent.Schema
}

// Fields of the StatusCondition.
func (StatusCondition) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.String("owner_uuid"),
		field.String("owner_type"),
		field.String("status"),
		field.String("status_text"),
		field.String("message"),
		field.Time("last_transition_time").
			SchemaType(map[string]string{
				dialect.MySQL:    "datetime",
				dialect.Postgres: "time with time zone",
			}),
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

// Edges of the StatusCondition.
func (StatusCondition) Edges() []ent.Edge {
	return []ent.Edge{}
}
