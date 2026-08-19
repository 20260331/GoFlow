package execution

import (
	"context"
	"errors"
	"time"
)

type Status string

const (
	Created   Status = "created"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Canceled  Status = "canceled"
	Paused    Status = "paused"
)

var (
	ErrNotFound         = errors.New("execution not found")
	ErrInvalidState     = errors.New("invalid execution state transition")
	ErrIdempotencyClaim = errors.New("idempotency key already exists")
)

type NodeRecord struct {
	Node      string        `json:"node"`
	Status    Status        `json:"status"`
	Attempts  int           `json:"attempts"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	StartedAt time.Time     `json:"started_at"`
	EndedAt   time.Time     `json:"ended_at"`
}

type Record struct {
	ID             string       `json:"id"`
	Chain          string       `json:"chain"`
	RuleVersion    int          `json:"rule_version"`
	Status         Status       `json:"status"`
	Input          any          `json:"input,omitempty"`
	Output         any          `json:"output,omitempty"`
	Error          string       `json:"error,omitempty"`
	IdempotencyKey string       `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	StartedAt      *time.Time   `json:"started_at,omitempty"`
	EndedAt        *time.Time   `json:"ended_at,omitempty"`
	HeartbeatAt    time.Time    `json:"heartbeat_at"`
	Revision       int64        `json:"revision"`
	Nodes          []NodeRecord `json:"nodes,omitempty"`
}

type Filter struct {
	Chain  string
	Status Status
	Limit  int
}

type Options struct {
	ID             string
	IdempotencyKey string
}

type Repository interface {
	Create(context.Context, Record) error
	Get(context.Context, string) (Record, error)
	Update(context.Context, Record) error
	AppendNode(context.Context, string, NodeRecord) error
	FindByIdempotency(context.Context, string, string) (Record, error)
	List(context.Context, Filter) ([]Record, error)
}
