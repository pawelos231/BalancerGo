// Package scenario decodes, resolves and compiles complete simulation documents.
package scenario

import (
	"load-balancer/internal/experiment/scenario/compilation"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/resolution"
)

// DecodeDocument reads a strict scenario document without resolving its timeline.
func DecodeDocument(data []byte) (models.Scenario, error) {
	return models.DecodeDocument(data)
}

// EncodeDocument preserves exact integers and checks document syntax.
func EncodeDocument(input models.Scenario) ([]byte, error) {
	return models.EncodeDocument(input)
}

// EncodeNormalizedDocument exposes effective states without expanding clients.
func EncodeNormalizedDocument(input models.Normalized) ([]byte, error) {
	return models.EncodeNormalizedDocument(input)
}

// Normalize validates and resolves every state without constructing runtime objects.
func Normalize(input models.Scenario) (models.Normalized, error) {
	return resolution.Normalize(input)
}

// Compile prepares immutable settings and the changes between complete states.
func Compile(input models.Scenario) (*compilation.Compiled, error) {
	return compilation.Compile(input)
}
