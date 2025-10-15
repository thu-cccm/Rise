package schema

import (
	"time"

	"nova/internal/biz"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Quota holds the schema definition for the Quota entity.
type Quota struct {
	ent.Schema
}

func (Quota) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table: "quotas",
		},
	}
}

// Fields of the Quota.
func (Quota) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.Int64("parent_id").Optional().Default(0),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("owner_type").NotEmpty(),
		field.String("owner_name").NotEmpty(),
		field.Int64("vcpus").
			Default(0),
		field.Int64("ram").
			Default(0),
		field.Int64("used_vcpus").
			Default(0),
		field.Int64("used_ram").
			Default(0),
		field.JSON("gpu", biz.TypedGPUQuota{}),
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

// Edges of the Quota.
func (Quota) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", Quota.Type),
		edge.From("parent", Quota.Type).
			Ref("children").
			Field("parent_id").
			Unique(),
		edge.To("quota_occupy_records", QuotaOccupyRecord.Type),
	}
}
