package secretprotocolheader

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreatePublishFixHeader(t *testing.T) {
	assert.Equal(t, byte(64), createPublishFixHeader(false, false, false))
	assert.Equal(t, byte(65), createPublishFixHeader(false, false, true))
	assert.Equal(t, byte(66), createPublishFixHeader(false, true, false))
	assert.Equal(t, byte(67), createPublishFixHeader(false, true, true))
	assert.Equal(t, byte(80), createPublishFixHeader(true, false, false))
	assert.Equal(t, byte(81), createPublishFixHeader(true, false, true))
	assert.Equal(t, byte(82), createPublishFixHeader(true, true, false))
	assert.Equal(t, byte(83), createPublishFixHeader(true, true, true))
}
