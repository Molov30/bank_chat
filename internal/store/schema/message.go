package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/Molov30/bank_chat/internal/types"
)

// Message holds the schema definition for the Message entity.
type Message struct {
	ent.Schema
}

// Fields of the Message.
func (Message) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", types.MessageID{}).
			Default(types.NewMessageID).
			StorageKey("id"),

		field.UUID("author_id", types.UserID{}).
			Immutable().
			Optional(),

		field.Bool("is_visible_for_client").
			Default(false),

		field.Bool("is_visible_for_manager").
			Default(false),

		field.Text("body").
			Immutable().
			MaxRuneLen(3000),

		field.Time("checked_at").
			Optional(),

		field.Bool("is_blocked").
			Default(false),

		field.Bool("is_service").
			Default(false).Immutable(),

		field.Time("created_at").
			Default(time.Now).Immutable(),

		field.UUID("chat_id", types.ChatID{}),

		field.UUID("problem_id", types.ProblemID{}),

		field.UUID("initial_request_id", types.RequestID{}).
			Optional().
			Immutable(),
	}
}

// Edges of the Message.
func (Message) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("chat", Chat.Type).
			Ref("messages").
			Required().
			Unique().
			Field("chat_id"),

		edge.From("problem", Problem.Type).
			Ref("messages").
			Unique().
			Required().
			Field("problem_id"),
	}
}

func (Message) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("chat_id", "is_visible_for_client", "created_at"),
		index.Fields("initial_request_id", "author_id", "problem_id").Unique(),
	}
}
