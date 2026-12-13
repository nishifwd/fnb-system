package models

import "time"

const (
	ReservationConfirmed = "confirmed"
	ReservationSeated    = "seated"
	ReservationCancelled = "cancelled"
	ReservationNoShow    = "no_show"
)

type Reservation struct {
	ID            int64     `json:"id"`
	Reference     string    `json:"reference"`
	CustomerName  string    `json:"customer_name"`
	Phone         string    `json:"phone"`
	PartySize     int64     `json:"party_size"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	DiningTableID *int64    `json:"dining_table_id"`
	Status        string    `json:"status" db:",default"`
	Note          *string   `json:"note"`
	Source        string    `json:"source" db:",default"`
	CreatedAt     time.Time `json:"-"`
	UpdatedAt     time.Time `json:"-"`
}

type FaqEntry struct {
	KnowledgeHooks `db:"-" json:"-"`
	ID             int64     `json:"id"`
	Question       string    `json:"question"`
	Answer         string    `json:"answer"`
	IsActive       bool      `json:"is_active"`
	SortOrder      int64     `json:"sort_order"`
	CreatedAt      time.Time `json:"-"`
	UpdatedAt      time.Time `json:"-"`
}

type KnowledgeChunk struct {
	ID             int64     `json:"id"`
	SourceKey      string    `json:"source_key"`
	SourceType     string    `json:"source_type"`
	Content        string    `json:"content"`
	ContentHash    string    `json:"content_hash"`
	Embedding      *string   `json:"-"`
	EmbeddingModel *string   `json:"-"`
	CreatedAt      time.Time `json:"-"`
	UpdatedAt      time.Time `json:"-"`
}

type ChatConversation struct {
	ID            int64     `json:"id"`
	PublicID      string    `json:"public_id"`
	DiningTableID *int64    `json:"dining_table_id"`
	CreatedAt     time.Time `json:"-"`
	UpdatedAt     time.Time `json:"-"`
}

type ChatMessage struct {
	ID                 int64     `json:"id"`
	ChatConversationID int64     `json:"chat_conversation_id"`
	Role               string    `json:"role"`
	Content            string    `json:"content"`
	LowConfidence      bool      `json:"low_confidence" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"-"`
}
