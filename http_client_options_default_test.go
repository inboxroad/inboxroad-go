package inboxroad_test

import (
	"github.com/inboxroad/inboxroad-go"
	"github.com/stretchr/testify/assert"
	"testing" //nolint:nolintlint,goimports,gofumpt,gci
)

func TestHTTPClientOptions_DefaultAuthScheme(t *testing.T) { //nolint:paralleltest
	h := inboxroad.NewHTTPClientOptions()
	assert.Equal(t, "X-API-Key", h.GetAuthScheme())
}
