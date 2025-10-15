package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// BillRecord holds the schema definition for the BillRecord entity.
type BillRecord struct {
	ent.Schema
}

// Fields of the BillRecord.
func (BillRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("object_type").
			Default(""),
		field.String("object_name").
			Default(""),
		field.String("object_task_name").
			Default(""),
		field.UUID("object_uuid", uuid.UUID{}),
		field.Int64("flavor_id"),
		field.Int64("cpu_amount").
			Default(0),
		field.Int64("allocated_cpu").
			Default(0),
		field.Int64("memory_amount").
			Default(0),
		field.Int64("allocated_memory").
			Default(0),
		field.Int64("gpu_amount").
			Default(0),
		field.String("allocated_gpu_card_manufacturer").
			Default(""),
		field.String("allocated_gpu_card_type").
			Default(""),
		field.Int64("allocated_gpu_cores").
			Default(0),
		field.Int64("allocated_gpu_memory").
			Default(0),
		field.Int64("allocated_gpu_count").
			Default(0),
		field.Int64("total_amount").
			Default(0),
		field.String("workspace_name").
			NotEmpty(),
		field.String("namespace").
			NotEmpty(),
		field.String("creator").
			NotEmpty(),
		field.String("statis_date").
			DefaultFunc(func() string {
				return time.Now().Format(time.DateOnly)
			}).
			Immutable(),
		field.String("statis_month").
			DefaultFunc(func() string {
				return time.Now().Format("2006-01")
			}).
			Immutable(),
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

// Edges of the BillRecord.
func (BillRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("flavor", Flavor.Type).
			Ref("bill_records").
			Required().
			Field("flavor_id").
			Unique(),
	}
}
