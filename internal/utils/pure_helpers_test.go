package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateArchiveFilePath(t *testing.T) {
	assert.Error(t, validateArchiveFilePath("/abs/path"))
	assert.Error(t, validateArchiveFilePath("../up"))
	assert.Error(t, validateArchiveFilePath("../../up"))
	assert.NoError(t, validateArchiveFilePath("relative/file.txt"))
}

func TestIsValidASCIILabel(t *testing.T) {
	assert.True(t, isValidASCIILabel("example"))
	assert.True(t, isValidASCIILabel("valid-123"))
	assert.False(t, isValidASCIILabel(""))
	assert.False(t, isValidASCIILabel("-leading"))
	assert.False(t, isValidASCIILabel("trailing-"))
	assert.False(t, isValidASCIILabel("has.dot"))
	assert.False(t, isValidASCIILabel(strings.Repeat("a", 64)))
}

func TestContainsLetter(t *testing.T) {
	assert.True(t, containsLetter("abc"))
	assert.True(t, containsLetter("123a"))
	assert.False(t, containsLetter("123"))
	assert.False(t, containsLetter(""))
}
