package logicruntime

import (
	"context"

	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/valuetypes"
)

func (r *Runtime) bindValues(ctx context.Context, space string, v *logicassets.Version, p *plan) error {
	bindings := p.Contract.ValueBindings
	if bindings == nil {
		return nil
	}
	known := map[string]string{}
	for _, port := range p.Contract.Inputs {
		known[port.Name] = port.Type
	}
	for name := range bindings.Inputs {
		if _, ok := known[name]; !ok {
			return invalid("value binding references undeclared input: %s", name)
		}
	}
	seen := map[string]bool{}
	bind := func(binding logicassets.ValueBinding, kind string) error {
		namespace := binding.Namespace
		if namespace == "" {
			namespace = space
		}
		if namespace != space && (v.Origin == nil || v.Origin.Kind != "function" || namespace != v.Origin.Namespace) {
			return invalid("Value Type namespace is not authorized by this asset")
		}
		if r.Values == nil {
			return invalid("Value Type registry is not configured")
		}
		canonical, err := r.Values.Get(ctx, namespace, binding.Definition.ID, binding.Definition.Version)
		if err != nil {
			return invalid("Value Type cannot be resolved")
		}
		if logicassets.ValueDigest(*canonical) != binding.Digest || logicassets.ValueDigest(binding.Definition) != binding.Digest {
			return invalid("Value Type snapshot differs from registry")
		}
		if primitive(kind) != primitive(canonical.BaseType) || primitive(kind) == "" {
			return invalid("Value Type base type differs from port")
		}
		if err = valuetypes.ValidateDefinition(*canonical); err != nil {
			return invalid("%v", err)
		}
		key := namespace + ":" + canonical.ID + "@" + canonical.Version
		if !seen[key] {
			seen[key] = true
			p.Dependencies = append(p.Dependencies, logicassets.Dependency{Kind: "value_type", ID: namespace + ":" + canonical.ID, Version: canonical.Version})
		}
		return nil
	}
	for _, port := range p.Contract.Inputs {
		if binding, ok := bindings.Inputs[port.Name]; ok {
			if err := bind(binding, port.Type); err != nil {
				return err
			}
		}
	}
	if bindings.Output != nil {
		return bind(*bindings.Output, p.Contract.Output.Type)
	}
	return nil
}
