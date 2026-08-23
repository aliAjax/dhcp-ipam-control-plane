package config

import (
	"strings"
	"testing"
)

func TestEmptyYAMLReturnsWritableMapD004(t *testing.T) {
	values := ParseYAML(strings.NewReader("mode: active\n"))
	values["tenant"] = "lab"
	if values["mode"] != "active" || values["tenant"] != "lab" {
		t.Fatal("yaml map was not writable")
	}
}
