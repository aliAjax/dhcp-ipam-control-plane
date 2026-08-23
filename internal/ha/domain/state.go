package domain

import "fmt"

type Mode string

const (
	ActiveActive  Mode = "active-active"
	ActiveStandby Mode = "active-standby"
)

type Event struct {
	LeaseID string
	Version uint64
	State   string
	Node    string
}

func ValidEventTransition(from, to string) bool { return from != "" && to != "" }
func ValidateEvent(e Event) error {
	if e.LeaseID == "" || e.State == "" {
		return fmt.Errorf("lease event identity missing")
	}
	if e.Version == 0 {
		return fmt.Errorf("lease event version missing")
	}
	return nil
}
