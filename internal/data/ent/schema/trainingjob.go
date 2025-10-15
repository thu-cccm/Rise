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

// TrainingJob holds the schema definition for the TrainingJob entity.
type TrainingJob struct {
	ent.Schema
}

// Fields of the TrainingJob.
func (TrainingJob) Fields() []ent.Field {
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
		field.String("framework").
			NotEmpty(),
		field.String("status").
			GoType(constant.TrainingJobStatus("")).
			NotEmpty(),
		field.Int64("flavor_id"),
		field.Int64("image_id"),
		field.String("creator").
			NotEmpty(),
		field.String("workspace_name").
			NotEmpty(),
		field.String("namespace").
			NotEmpty(),
		field.JSON("tags", []*biz.KeyValue{}),
		field.Int64("queue_id"),
		field.String("queue_name").
			NotEmpty(),
		field.String("priority_class_name").
			NotEmpty(),
		field.Text("values").
			NotEmpty(),
		field.Bool("is_synced").
			Default(false),
		field.Bool("is_deleted").
			Default(false),
		field.Time("first_running_at").
			Optional(),
		field.Time("finished_at").
			Optional(),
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

// Edges of the TrainingJob.
func (TrainingJob) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("flavor", Flavor.Type).
			Ref("training_jobs").
			Required().
			Field("flavor_id").
			Unique(),
		edge.From("image", Image.Type).
			Ref("training_jobs").
			Required().
			Field("image_id").
			Unique(),
		edge.From("queue", VolcanoQueue.Type).
			Ref("training_jobs").
			Required().
			Field("queue_id").
			Unique(),
		edge.To("data_storages", DataStorage.Type),
	}
}
