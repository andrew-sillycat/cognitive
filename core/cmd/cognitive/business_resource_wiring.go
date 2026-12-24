package main

import (
	"fmt"
	"strings"

	"dintal.io/harvest/aip/mcp"
	"dintal.io/harvest/aip/skill"
	"dintal.io/harvest/foundry/catalog"
	"dintal.io/harvest/foundry/pipeline"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func registerHTTPBusinessResource(registry *catalog.RuntimeBusinessResourceRegistry, modelVersion string) {
	registry.Upsert(catalog.RuntimeBusinessResource{
		ID: "cognitive-http-api", Name: "Cognitive HTTP API", Description: "认知服务当前装配的 HTTP 接口集合。",
		Type: schema.BusinessResourceTypeAPI, Subtype: "http", ResourceRef: "api://cognitive-http@" + modelVersion,
		Version: modelVersion, Status: catalog.BusinessResourceReady, LifecycleStage: schema.BusinessResourceStageSupply,
		OwnerRef: "runtime://harvest/cognitive-transport", AccessMode: schema.BusinessResourceAccessInternal,
		ImplementationRef: "runtime://harvest/cognitive-transport@" + modelVersion,
	})
}

func registerSkillBusinessResources(registry *catalog.RuntimeBusinessResourceRegistry, engine *skill.Engine) {
	if registry == nil || engine == nil {
		return
	}
	for id, pack := range engine.Packs() {
		status := catalog.BusinessResourceReady
		reason := ""
		if !engine.RuntimeReady(id) {
			status = catalog.BusinessResourceUnavailable
			reason = fmt.Sprintf("native handler %q is not registered", pack.Runtime.Handler)
		}
		registry.Upsert(catalog.RuntimeBusinessResource{
			ID: "skill-" + id, Name: pack.Name, Description: pack.Description, Type: schema.BusinessResourceTypeSkill,
			Subtype: "skill_pack", ResourceRef: fmt.Sprintf("skill://%s@%s", id, pack.Version), Version: pack.Version,
			Status: status, StatusReason: reason, LifecycleStage: schema.BusinessResourceStageSupply,
			OwnerRef: "runtime://harvest/skill-engine", AccessMode: schema.BusinessResourceAccessInternal,
			ImplementationRef: fmt.Sprintf("skill://%s@%s", id, pack.Version),
		})
	}
}

func registerOperatorBusinessResources(
	registry *catalog.RuntimeBusinessResourceRegistry,
	operators pipeline.OperatorRegistry,
	adapters pipeline.RuntimeAdapterRegistry,
) {
	if registry == nil || operators == nil {
		return
	}
	for _, operator := range operators.List() {
		ready := false
		if adapters != nil {
			_, ready = adapters.ResolveRuntimeAdapter(operator.Implementation)
		}
		status := catalog.BusinessResourceReady
		reason := ""
		if !ready {
			status = catalog.BusinessResourceUnavailable
			reason = "operator contract is loaded but its production runtime adapter is not registered"
		}
		registry.Upsert(catalog.RuntimeBusinessResource{
			ID:   "operator-" + strings.NewReplacer("@", "-", ".", "-", "/", "-").Replace(operator.Ref),
			Name: operator.Name, Description: operator.Description, Type: schema.BusinessResourceTypeTool,
			Subtype: "pipeline_operator", ResourceRef: "tool://pipeline/" + operator.Ref,
			Version: resourceVersion(operator.Ref), Status: status, StatusReason: reason,
			LifecycleStage: schema.BusinessResourceStageSupply, OwnerRef: "runtime://harvest/pipeline",
			AccessMode: schema.BusinessResourceAccessInternal, ImplementationRef: operator.Implementation,
		})
	}
}

func registerMCPBusinessResources(
	registry *catalog.RuntimeBusinessResourceRegistry,
	server *mcp.Server,
	serverName, serverVersion string,
	configured bool,
) {
	if registry == nil || server == nil {
		return
	}
	status := catalog.BusinessResourceReady
	reason := ""
	if !configured {
		status = catalog.BusinessResourceUnavailable
		reason = "MCP authentication secret or tenant is not configured"
	}
	registry.Upsert(catalog.RuntimeBusinessResource{
		ID: serverName, Name: "Harvest MCP", Description: "认知能力的 MCP Server。",
		Type: schema.BusinessResourceTypeMCP, Subtype: "server", ResourceRef: fmt.Sprintf("mcp://%s@%s", serverName, serverVersion),
		Version: serverVersion, Status: status, StatusReason: reason, LifecycleStage: schema.BusinessResourceStageSupply,
		OwnerRef: "runtime://harvest/mcp", AccessMode: schema.BusinessResourceAccessRestricted,
		ImplementationRef: "runtime://harvest/mcp-server@" + serverVersion,
	})
	for _, tool := range server.Registry().Tools() {
		registry.Upsert(catalog.RuntimeBusinessResource{
			ID: "mcp-tool-" + tool.Name, Name: tool.Name, Description: tool.Description,
			Type: schema.BusinessResourceTypeTool, Subtype: "mcp_tool",
			ResourceRef: fmt.Sprintf("tool://%s/%s@%s", serverName, tool.Name, serverVersion), Version: serverVersion,
			Status: status, StatusReason: reason, LifecycleStage: schema.BusinessResourceStageSupply,
			OwnerRef: "runtime://harvest/mcp", AccessMode: schema.BusinessResourceAccessRestricted,
			ImplementationRef: "mcp-tool://" + tool.Name,
		})
	}
}

func resourceVersion(ref string) string {
	index := strings.LastIndex(ref, "@")
	if index < 0 || index == len(ref)-1 {
		return ""
	}
	return ref[index+1:]
}
