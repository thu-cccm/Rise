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

// Flavor holds the schema definition for the Flavor entity.
type Flavor struct {
	ent.Schema
}

// Fields of the Flavor.
func (Flavor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("name").
			NotEmpty(),
		field.String("description").
			Optional(),
		field.Int64("vcpus").
			Default(0),
		field.Int64("ram").
			Default(0),
		field.Int64("disk").
			Default(0),
		field.String("type").
			NotEmpty(),
		field.String("arch").
			NotEmpty(),
		field.String("gpu_flavor_name").
			Optional(),
		field.JSON("gpu_flavor_info", biz.GpuFlavor{}).
			Optional(),
		field.String("card_manufacturer").
			Optional(),
		field.String("card_type").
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

// Edges of the Flavor.
func (Flavor) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("instances", Instance.Type),
		edge.To("training_jobs", TrainingJob.Type),
		edge.To("bill_records", BillRecord.Type),
		edge.To("inference_versions", InferenceVersion.Type),
	}
}
