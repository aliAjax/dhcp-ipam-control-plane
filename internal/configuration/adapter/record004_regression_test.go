package adapter

import (
	"github.com/example/dhcp-ipam-control/internal/configuration/domain"
	"testing"
)

func TestValidatorHandlesZeroPayloadD004(t *testing.T) {
	if err := Validate(domain.Config{ID: "cfg-1", Version: 1}); err != nil {
		t.Fatalf("zero payload rejected: %v", err)
	}
}
