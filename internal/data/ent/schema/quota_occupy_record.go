package schema

import (
	"nova/internal/biz"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// QuotaOccupyRecord holds the schema definition for the QuotaOccupyRecord entity.
type QuotaOccupyRecord struct {
	ent.Schema
}

func (QuotaOccupyRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table: "quota_occupy_records",
		},
	}
}

// Fields of the QuotaOccupyRecord.
func (QuotaOccupyRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("object_type").NotEmpty(),
		field.UUID("object_uuid", uuid.UUID{}).
			Unique(),
		field.JSON("basis", &biz.QuotaDeductionBasis{}).
			Optional(),
		field.String("project_name").NotEmpty(),
		field.Int64("quota_id"),
		field.String("status"),
		field.Strings("reasons"),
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

// Edges of the QuotaOccupyRecord.
func (QuotaOccupyRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("quota", Quota.Type).
			Ref("quota_occupy_records").
			Field("quota_id").
			Required().
			Unique(),
	}
}
