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

type VolcanoConfigmap struct {
	ent.Schema
}

func (VolcanoConfigmap) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("name").
			NotEmpty(),
		field.String("namespace").
			NotEmpty(),
		field.String("config_key").
			NotEmpty(),
		field.String("actions").
			Default(""),
		field.JSON("tiers", []biz.VolcanoConfigmapTier{}),
		field.String("version").
			Default(""),
		field.Int64("template_id").
			Default(0).
			Optional(),
		field.Bool("is_enabled").
			Default(false),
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

func (VolcanoConfigmap) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("template_impl", VolcanoConfigmap.Type).
			From("template").
			Field("template_id").
			Unique(),
	}
}
