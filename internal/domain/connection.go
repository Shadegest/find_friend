package domain

import "time"

type ConnectionStatus string

const (
	ConnectionPending  ConnectionStatus = "PENDING"
	ConnectionAccepted ConnectionStatus = "ACCEPTED"
	ConnectionRejected ConnectionStatus = "REJECTED"
)

type Connection struct {
	ID int

	RequesterID int
	ReceiverID  int

	Status ConnectionStatus

	CreatedAt time.Time
}
