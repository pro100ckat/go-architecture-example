package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTrip_Validate(t *testing.T) {
	// организуйте свой код в тестах по паттерну AAA
	trip := Trip{ID: 0}

	err := trip.Validate()

	assert.Error(t, err)

	trip = Trip{ID: 1}

	assert.NoError(t, trip.Validate())
}
