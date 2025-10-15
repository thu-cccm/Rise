package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type VolcanoQueueWorkspace struct {
	ent.Schema
}

func (VolcanoQueueWorkspace) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "volcano_queues_workspaces"},
	}
}

func (VolcanoQueueWorkspace) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.Int64("volcano_queue_id"),
		field.String("workspace_name").
			NotEmpty(),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			SchemaType(map[string]string{
				dialect.MySQL:    "datetime",
				dialect.Postgres: "time with time zone",
			}),
	}
}

func (VolcanoQueueWorkspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("volcano_queue", VolcanoQueue.Type).
			Ref("volcano_queue_workspaces").
			Unique().
			Required().
			Field("volcano_queue_id"),
	}
}
