package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type ModelBilling struct {
	ent.Schema
}

func (ModelBilling) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.Int64("log_id").
			Default(0),
		field.String("username").
			NotEmpty(),
		field.Int64("log_type").
			Default(0),
		field.String("content").
			NotEmpty(),
		field.String("token_name").
			NotEmpty(),
		field.String("model_name").
			NotEmpty(),
		field.Int64("quota").
			Default(0),
		field.Int64("prompt_tokens").
			Default(0),
		field.Int64("completion_tokens").
			Default(0),
		field.Int64("total_tokens").
			Default(0),
		field.Int64("amount").
			Default(0),
		field.Int64("channel").
			Default(0),
		field.String("request_id").
			NotEmpty(),
		field.Int64("elapsed_time").
			Default(0),
		field.Bool("is_stream").
			Default(true),
		field.Bool("system_prompt_reset").
			Default(false),
		field.Time("log_created_at"),
		field.String("log_day"),
		field.String("log_month"),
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

func (ModelBilling) Edges() []ent.Edge {
	return []ent.Edge{}
}
