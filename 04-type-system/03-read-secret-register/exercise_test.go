package readsecretregister

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseChannelControlRegister(t *testing.T) {
	a,b,c,d := parseChannelControlRegister(1408637460)
	assert.Equal(t, []byte{0x53, 0xF6, 0x1A, 0x14}, []byte{a,b,c,d})

	a,b,c,d = parseChannelControlRegister(0xdeadbeef)
	assert.Equal(t, []byte{0xDE, 0xAD, 0xBE, 0xEF}, []byte{a,b,c,d})

	a,b,c,d = parseChannelControlRegister(0x01234567)
	assert.Equal(t, []byte{0x01, 0x23, 0x45, 0x67}, []byte{a,b,c,d})
}
