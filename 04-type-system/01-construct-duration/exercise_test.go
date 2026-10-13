package constructduration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructDuration(t *testing.T) {
	assert.Equal(t, `1h0m2s`, constructDuration(1, 2).String())
	assert.Equal(t, `4h0m7s`, constructDuration(4, 7).String())
	assert.Equal(t, `12h0m23s`, constructDuration(12, 23).String())
}
