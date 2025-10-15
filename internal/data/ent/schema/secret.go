package schema

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"time"

	"nova/internal/biz"
	"nova/internal/kit"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Secret holds the schema definition for the Secret entity.
type Secret struct {
	ent.Schema
}

var SecretDataKey []byte = []byte("life_is_patience")

// Fields of the Secret.
func (Secret) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("name").
			NotEmpty(),
		field.String("description").
			Default(""),
		field.String("scope").
			NotEmpty(),
		field.String("type").
			NotEmpty(),
		field.String("data").
			GoType(biz.SecretData{}).
			ValueScanner(field.ValueScannerFunc[biz.SecretData, *sql.NullString]{
				V: func(sd biz.SecretData) (driver.Value, error) {
					sdBytes, err := json.Marshal(sd)
					if err != nil {
						return nil, err
					}
					encrypted, err := kit.Encrypt(SecretDataKey, sdBytes)
					if err != nil {
						return nil, err
					}
					return encrypted, nil
				},
				S: func(ns *sql.NullString) (biz.SecretData, error) {
					if !ns.Valid {
						return biz.SecretData{}, nil
					}
					decrypted, err := kit.Decrypt(SecretDataKey, ns.String)
					if err != nil {
						return biz.SecretData{}, err
					}
					var sd biz.SecretData
					err = json.Unmarshal([]byte(decrypted), &sd)
					if err != nil {
						return biz.SecretData{}, err
					}
					return sd, nil
				},
			}),
		field.String("creator").
			NotEmpty(),
		field.String("workspace_name").
			Optional(),
		field.String("namespace").
			Optional(),
		field.Bool("is_enabled").
			Default(true),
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

// Edges of the Secret.
func (Secret) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("instances", Instance.Type).
			Ref("secrets"),
		edge.To("repositories", Repository.Type),
		edge.From("sftpusers", SftpUser.Type).
			Ref("secrets"),
	}
}
