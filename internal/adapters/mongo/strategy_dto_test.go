package mongo

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/quinn9x/trader-monorepo/internal/domain"
)

func TestFromStrategyCoreToDTO(t *testing.T) {
	t.Parallel()

	mockedMongoID := "68e6bc21731dcf55202ad7fc"
	mockedObjectID, err := bson.ObjectIDFromHex(mockedMongoID)
	assert.Nil(t, err)

	// Table-driven tests
	testCases := []struct {
		Name   string
		Input  *domain.Strategy
		Output *StrategyDTO
		Error  error
	}{
		{
			Name:   "nil input returns error",
			Input:  nil,
			Output: nil,
			Error:  errors.New("invalid input strategy"),
		},
		{
			Name: "empty mongo id should not populate id",
			Input: &domain.Strategy{
				ID:          "",
				Name:        "name",
				Description: "description",
			},
			Output: &StrategyDTO{
				ID:          bson.NilObjectID,
				Name:        "name",
				Description: "description",
			},
			Error: nil,
		},
		{
			Name: "invalid mongo id return error",
			Input: &domain.Strategy{
				ID:          "invalid mongo id",
				Name:        "name",
				Description: "description",
			},
			Output: nil,
			Error:  errors.New("invalid strategy id: 'invalid mongo id'"),
		},
		{
			Name: "strategy successfully processed",
			Input: &domain.Strategy{
				ID:          mockedMongoID,
				Name:        "name",
				Description: "description",
			},
			Output: &StrategyDTO{
				ID:          mockedObjectID,
				Name:        "name",
				Description: "description",
			},
			Error: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(tt *testing.T) {
			tt.Parallel()

			output, err := fromStrategyCoreToDTO(tc.Input)

			if tc.Error != nil {
				assert.Nil(tt, output)
				assert.NotNil(tt, err)
				assert.EqualValues(tt, tc.Error.Error(), err.Error())
				return
			}

			assert.Nil(tt, err)
			assert.NotNil(tt, output)
			assert.EqualValues(tt, tc.Output.ID, output.ID)
			assert.EqualValues(tt, tc.Output.Name, output.Name)
			assert.EqualValues(tt, tc.Output.Description, output.Description)
		})
	}

	// t.Run("nil input returns error", func(tt *testing.T) {
	// 	tt.Parallel()

	// 	output, err := fromStrategyCoreToDTO(nil)

	// 	// Case 1: use manual
	// 	// if output != nil {
	// 	// 	tt.Fatal("unexpected output when nil value is passed")
	// 	// }

	// 	// if err == nil {
	// 	// 	tt.Fatal("expected error when nil value is passed")
	// 	// }

	// 	// if err.Error() != "invalid input strategy" {
	// 	// 	tt.Fatalf("expecting 'invalid input strategy', got '%s'", err.Error())
	// 	// }

	// 	// Case 2: use testify
	// 	assert.Nil(tt, output)
	// 	assert.NotNil(tt, err)
	// 	assert.EqualValues(tt, "invalid input strategy", err.Error())
	// })

	// t.Run("invalid mongo id return error", func(tt *testing.T) {
	// 	tt.Parallel()

	// 	input := &domain.Strategy{
	// 		ID:          "invalid mongo id",
	// 		Name:        "name",
	// 		Description: "description",
	// 	}

	// 	output, err := fromStrategyCoreToDTO(input)

	// 	// Case 1: use manual
	// 	// if output != nil {
	// 	// 	tt.Fatal("unexpected output when nil value is passed")
	// 	// }

	// 	// if err == nil {
	// 	// 	tt.Fatal("expected error when nil value is passed")
	// 	// }

	// 	// if err.Error() != "invalid strategy id: 'invalid mongo id'" {
	// 	// 	tt.Fatalf("expecting 'invalid strategy id: '%s'', got '%s'", input.ID, err.Error())
	// 	// }

	// 	// Case 2: use testify
	// 	assert.Nil(tt, output)
	// 	assert.NotNil(tt, err)
	// 	assert.EqualValues(tt, "invalid strategy id: 'invalid mongo id'", err.Error())
	// })

	// t.Run("strategy successfully processed", func(tt *testing.T) {
	// 	tt.Parallel()

	// 	input := &domain.Strategy{
	// 		ID:          bson.NewObjectID().Hex(),
	// 		Name:        "name",
	// 		Description: "description",
	// 	}

	// 	output, err := fromStrategyCoreToDTO(input)

	// 	// Case 1: use manual
	// 	// if err != nil {
	// 	// 	tt.Fatal("not expected any error when valid value is passed")
	// 	// }

	// 	// if output == nil {
	// 	// 	tt.Fatal("expected a valid output when a valid input is passed")
	// 	// }

	// 	// if input.ID != output.ID.Hex() {
	// 	// 	tt.Fatalf("expecting id '%s', got '%s'", input.ID, output.ID.Hex())
	// 	// }

	// 	// // if input.Name != output.Name {
	// 	// // 	tt.Fatalf("expecting name '%s', got '%s'", input.Name, output.Name)
	// 	// // }

	// 	// // if input.Description != output.Description {
	// 	// // 	tt.Fatalf("expecting description '%s', got '%s'", input.Description, output.Description)
	// 	// // }

	// 	// Case 2: use testify
	// 	assert.Nil(tt, err)
	// 	assert.NotNil(tt, output)
	// 	assert.EqualValues(tt, input.ID, output.ID.Hex())
	// })
}

func TestFromStrategyDTOToCore(t *testing.T) {
	t.Parallel()

	mockedMongoID := "68e6bc21731dcf55202ad7fc"
	mockedObjectID, err := bson.ObjectIDFromHex(mockedMongoID)
	assert.Nil(t, err)

	testCases := []struct {
		Name   string
		Input  *StrategyDTO
		Output domain.Strategy
	}{
		{
			Name: "strategy successfully processed",
			Input: &StrategyDTO{
				ID:          mockedObjectID,
				Name:        "name",
				Description: "description",
			},
			Output: domain.Strategy{
				ID:          mockedMongoID,
				Name:        "name",
				Description: "description",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(tt *testing.T) {
			tt.Parallel()

			output := fromStrategyDTOToCore(tc.Input)

			assert.NotNil(tt, output)
			assert.EqualValues(tt, tc.Output.ID, output.ID)
			assert.EqualValues(tt, tc.Output.Name, output.Name)
			assert.EqualValues(tt, tc.Output.Description, output.Description)
		})
	}
}
