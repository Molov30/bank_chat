package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/Molov30/bank_chat/internal/types"
)

// Problem holds the schema definition for the Problem entity.
type Problem struct {
	ent.Schema
}

// Fields of the Problem.
func (Problem) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", types.ProblemID{}).
			Default(types.NewProblemID).
			StorageKey("id"),

		field.Time("resolved_at").
			Optional(),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),

		field.UUID("manager_id", types.UserID{}).
			Optional(),

		field.UUID("chat_id", types.ChatID{}),
	}
}

// Edges of the Problem.
func (Problem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("chat", Chat.Type).
			Ref("problems").
			Unique().
			Required().
			Field("chat_id"),

		edge.To("messages", Message.Type),
	}
}
