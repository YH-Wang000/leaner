package rag

import (
	"context"
	"encoding/json"
	"log"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type JsonTextInput struct {
	RawData string `json:"raw_data" jsonschema_description:"Json text without being validated"`
}

type JsonValidateOutput struct {
	IsValid bool `json:"is_valid" jsonschema_description:"result of validation"`
}

func NewJsonValidator() tool.InvokableTool {
	jsonValidatorTool, err := utils.InferTool("json_text_validator", "check if a text is json format, return validation result",
		func(ctx context.Context, input *JsonTextInput) (output *JsonValidateOutput, err error) {
			return &JsonValidateOutput{IsValid: json.Valid([]byte(input.RawData))}, nil
		},
	)
	if err != nil {
		log.Fatalf("failed to create search book tool: %v", err)
	}
	return jsonValidatorTool
}
