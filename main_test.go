package main

// Пишите тесты в этом файле

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(0)
	assert.Len(t, data, 0)

	data = generateRandomElements(3)
	assert.Len(t, data, 3)
}

func TestMaximum(t *testing.T) {
	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, 5, maximum([]int{5}))
	assert.Equal(t, 5, maximum([]int{1, 5, 2, 3, 4}))
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 5, 2, 3, 4}
	assert.Equal(t, 5, maxChunks(data))
	assert.Equal(t, 0, maxChunks([]int{}))
}
