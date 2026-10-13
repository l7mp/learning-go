package repaint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRepaintColor(t *testing.T) {
	c, err := repaintColor("violet")
	assert.Equal(t, "amber", c)
	assert.NoError(t, err)

	c, err = repaintColor("amber")
	assert.Equal(t, "violet", c)
	assert.NoError(t, err)

	c, err = repaintColor("xxx")
	assert.Equal(t, "", c)
	assert.Error(t, err)
}
