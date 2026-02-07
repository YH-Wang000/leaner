package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestName(t *testing.T) {
	service, err := NewEinoModelService()
	assert.Nil(t, err)
	err = service.GenerateResponse(context.TODO(), []ModelMessage{
		{
			Role:    MsgRoleUser,
			Content: "hello",
		},
	}, func(chunk string) error {
		return nil
	})
	assert.Nil(t, err)
}
