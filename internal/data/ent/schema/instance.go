package schema

import (
	"time"

	"nova/internal/biz"
	"nova/internal/constant"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Instance holds the schema definition for the Instance entity.
type Instance struct {
	ent.Schema
}

// Fields of the Instance.
func (Instance) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("task_name").
			NotEmpty(),
		field.String("name").
			NotEmpty(),
		field.String("status").
			GoType(constant.PodStatus("")).
			NotEmpty(),
		field.String("event_status").
			GoType(constant.CustomPodEventStatus("")).
			Optional(),
		field.Int64("flavor_id"),
		field.UUID("flavor_uuid", uuid.UUID{}),
		field.Int64("image_id"),
		field.UUID("image_uuid", uuid.UUID{}),
		field.String("creator").
			NotEmpty(),
		field.String("workspace_name").
			NotEmpty(),
		field.String("namespace").
			NotEmpty(),
		field.JSON("tags", []*biz.KeyValue{}),
		field.Text("values").
			NotEmpty(),
		field.Bool("is_synced").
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

// Edges of the Instance.
func (Instance) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("flavor", Flavor.Type).
			Ref("instances").
			Required().
			Field("flavor_id").
			Unique(),
		edge.From("image", Image.Type).
			Ref("instances").
			Required().
			Field("image_id").
			Unique(),
		edge.To("data_storages", DataStorage.Type),
		edge.To("secrets", Secret.Type),
	}
}
