package schema

import (
	"database/sql"
	"database/sql/driver"
	"time"

	"nova/internal/kit"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// SftpUser holds the schema definition for the SftpUser entity.
type SftpUser struct {
	ent.Schema
}

var sftpUserPasswordKey []byte = []byte("life_is_patience")

// Fields of the SftpUser.
func (SftpUser) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.UUID("uuid", uuid.UUID{}).
			Unique(),
		field.String("username").
			NotEmpty(),
		field.String("password").
			NotEmpty().
			ValueScanner(field.ValueScannerFunc[string, *sql.NullString]{
				V: func(s string) (driver.Value, error) {
					encrypted, err := kit.Encrypt(sftpUserPasswordKey, []byte(s))
					if err != nil {
						return nil, err
					}
					return encrypted, nil
				},
				S: func(ns *sql.NullString) (string, error) {
					if !ns.Valid {
						return "", nil
					}
					decrypted, err := kit.Decrypt(sftpUserPasswordKey, ns.String)
					if err != nil {
						return "", err
					}
					return string(decrypted), nil
				},
			}),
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

// Edges of the SftpUser.
func (SftpUser) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("data_storages", DataStorage.Type),
		edge.To("secrets", Secret.Type),
	}
}
