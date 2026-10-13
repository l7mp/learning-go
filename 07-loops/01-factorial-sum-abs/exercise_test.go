package factorial

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalcFactorialOrSumOrAbs(t *testing.T) {
	
	assert.Equal(t, 3628800, calcFactorial(10))
	assert.Equal(t, 24, calcFactorial(4))
	assert.Equal(t, 1, calcFactorial(1))
	
	
	
}
