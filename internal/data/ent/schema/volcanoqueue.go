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

type VolcanoQueue struct {
	ent.Schema
}

func (VolcanoQueue) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("name").
			NotEmpty().
			Unique(),
		field.String("alias_name").
			NotEmpty(),
		field.Bool("reclaimable"),
		field.Int32("weight"),
		field.JSON("status", biz.VolcanoQueueStatus{}),
		field.String("creator").
			NotEmpty().
			Default("admin"),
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
		field.Time("synced_at").
			Default(time.Now).
			SchemaType(map[string]string{
				dialect.MySQL:    "datetime",
				dialect.Postgres: "time with time zone",
			}),
	}
}

func (VolcanoQueue) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("volcano_queue_workspaces", VolcanoQueueWorkspace.Type),
		edge.To("training_jobs", TrainingJob.Type),
	}
}
