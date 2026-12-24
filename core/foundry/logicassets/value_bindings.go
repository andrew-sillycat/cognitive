package logicassets

import (
	"encoding/json"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// PortValidationBindings 保留函数端口迁移至逻辑资产时的内联 ValidationDef 边界断言（无外部 ValueType 表依赖）。
type PortValidationBindings struct {
	Inputs map[string]schema.ValidationDef `json:"inputs,omitempty"`
	Output *schema.ValidationDef           `json:"output,omitempty"`
}

// ConvertFunctionWithValidations 将函数契约（含端口内联 ValidationDef）转换为逻辑资产草稿。
func ConvertFunctionWithValidations(namespace, project string, source functions.Definition) (Definition, error) {
	d, err := ConvertFunction(namespace, project, source)
	if err != nil || len(source.Spec.Outputs) != 1 {
		return d, err
	}
	bindings := PortValidationBindings{Inputs: map[string]schema.ValidationDef{}}
	hasAny := false
	for _, port := range source.Spec.Inputs {
		if port.Validation != nil {
			bindings.Inputs[port.Name] = *port.Validation
			hasAny = true
		}
	}
	if outVal := source.Spec.Outputs[0].Validation; outVal != nil {
		copied := *outVal
		bindings.Output = &copied
		hasAny = true
	}
	if !hasAny {
		return d, nil
	}
	var contract map[string]json.RawMessage
	if err = json.Unmarshal(d.Contract, &contract); err != nil {
		return d, err
	}
	contract["port_validations"], err = json.Marshal(bindings)
	if err != nil {
		return d, err
	}
	d.Contract, err = json.Marshal(contract)
	return d, err
}
