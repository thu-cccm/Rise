package schema

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"time"

	"nova/internal/biz"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Billing holds the schema definition for the Billing entity.
type Billing struct {
	ent.Schema
}

// Fields of the Billing.
func (Billing) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("level").
			GoType(biz.BillingLevel("")),
		field.String("resource").
			GoType(biz.BillingResource("")),
		field.String("name").
			Default(""),
		field.String("workspace_name").
			Default(""),
		field.String("description").
			Default(""),
		field.String("data").
			GoType(biz.BillingData{}).
			ValueScanner(field.ValueScannerFunc[biz.BillingData, *sql.NullString]{
				V: func(sd biz.BillingData) (driver.Value, error) {
					bytes, err := json.Marshal(sd)
					return string(bytes), err
				},
				S: func(ns *sql.NullString) (biz.BillingData, error) {
					if !ns.Valid {
						return biz.BillingData{}, nil
					}
					data := biz.BillingData{}
					err := json.Unmarshal([]byte(ns.String), &data)
					if err != nil {
						return biz.BillingData{}, err
					}
					return data, nil
				},
			}),
		field.Int64("cost").
			Default(0),
		field.Int64("period").
			GoType(time.Duration(0)),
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

// Edges of the Billing.
func (Billing) Edges() []ent.Edge {
	return nil
}
