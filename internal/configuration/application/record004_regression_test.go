package application

import (
	"context"
	"testing"

	"github.com/example/dhcp-ipam-control/internal/configuration/domain"
)

func TestMinimalConfigPublishDoesNotPanicD004(t *testing.T) {
	service := New()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("minimal config panicked: %v", recovered)
		}
	}()
	config, err := service.Draft(context.Background(), domain.Config{ID: "cfg-1", Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	if config.Payload == nil {
		t.Fatal("draft returned nil payload")
	}
	if _, err := service.Publish(context.Background(), config.ID); err != nil {
		t.Fatal(err)
	}
}
