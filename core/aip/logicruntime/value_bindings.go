package logicruntime

import (
	"context"

	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func (r *Runtime) bindValues(_ context.Context, _ string, _ *logicassets.Version, p *plan) error {
	if p.Contract.LegacyValueBindings != nil {
		return invalid("%s", schema.ErrValueTypeRetired.Error())
	}
	bindings := p.Contract.PortValidations
	if bindings == nil {
		return nil
	}
	known := map[string]string{}
	for _, port := range p.Contract.Inputs {
		known[port.Name] = port.Type
	}
	for name, valDef := range bindings.Inputs {
		if _, ok := known[name]; !ok {
			return invalid("port validation references undeclared input: %s", name)
		}
		v := valDef
		if err := schema.ValidateValidationDef(&v); err != nil {
			return invalid("input %s validation: %v", name, err)
		}
	}
	if bindings.Output != nil {
		if err := schema.ValidateValidationDef(bindings.Output); err != nil {
			return invalid("output validation: %v", err)
		}
	}
	return nil
}
