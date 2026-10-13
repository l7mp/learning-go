package pointerbasic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRetrieveValue(t *testing.T) {
	
	var x int
	x = 100
	assert.Equal(t, x, retrieveValue(&x))
	x = -100
	assert.Equal(t, x, retrieveValue(&x))
	x = 1
	assert.Equal(t, x, retrieveValue(&x))
	x = 11
	assert.Equal(t, x, retrieveValue(&x))
	

	

	
}
