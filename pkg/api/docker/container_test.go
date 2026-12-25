package docker_test

import (
	"testing"

	"github.com/synology-community/go-synology/pkg/api/docker"
	"github.com/synology-community/go-synology/pkg/query"
)

func TestContainerDeleteRemovesProfile(t *testing.T) {
	values, err := query.Values(docker.ContainerDeleteRequest{Name: "test", Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := values.Get("preserve_profile"); got != "false" {
		t.Errorf("preserve_profile = %q, want explicit false", got)
	}
}
