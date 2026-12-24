package ontologydesign

import (
	"context"
	"net/url"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"gopkg.in/yaml.v3"
)

// Export returns a model source, never the server's connection configuration.
// Reject suspect runtime bindings rather than making a lossy partial export.
func (s *Service) Export(ctx context.Context, tenant, base string, revision int) ([]byte, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if base != d.base || revision != d.revision {
		return nil, ErrConflict
	}
	if err := modelcheck.ValidateRelationDefinitions(d.model); err != nil {
		return nil, invalid("无法导出，%v", err)
	}
	if err := checkGraphTemplates(d.published, d.model); err != nil {
		return nil, invalid("无法导出，%v", err)
	}
	for _, b := range d.model.StorageBindings {
		if b.ValidateDeploymentNeutral() != nil {
			return nil, invalid("模型存储绑定包含连接配置，无法导出")
		}
	}
	for _, b := range d.model.BusinessResources {
		if b.ValidateDeploymentNeutral() != nil {
			return nil, invalid("模型资源包含连接配置，无法导出")
		}
	}
	// An exported draft has not been released or signed. A source digest
	// assigned when the original pack was loaded cannot attest to these edits.
	if d.model.Source != nil && d.document().Dirty {
		d.model.Source.ContentHash = ""
	}
	var root yaml.Node
	if err := root.Encode(d.model); err != nil {
		return nil, err
	}
	if hasCredential(&root) {
		return nil, invalid("模型包含疑似凭据，请先改为凭据引用")
	}
	return yaml.Marshal(&root)
}

func hasCredential(n *yaml.Node) bool {
	if n.Kind == yaml.ScalarNode && strings.Contains(n.Value, "://") {
		if uri, err := url.Parse(n.Value); err == nil {
			if uri.User != nil {
				return true
			}
			for k := range uri.Query() {
				if credentialKey(k) {
					return true
				}
			}
		}
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			// A field named "password" may be declared in a schema. Only a
			// scalar value can represent an inline secret in its place.
			if v := n.Content[i+1]; v.Kind == yaml.ScalarNode && v.Value != "" && credentialKey(n.Content[i].Value) {
				return true
			}
		}
	}
	for _, child := range n.Content {
		if hasCredential(child) {
			return true
		}
	}
	return false
}

func credentialKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	key = strings.ReplaceAll(strings.ReplaceAll(key, "-", ""), "_", "")
	switch key {
	case "password", "passwd", "secret", "token", "credential", "credentials", "dsn",
		"accesstoken", "refreshtoken", "accesskey", "apikey", "secretkey", "clientsecret",
		"authorization", "privatekey", "secretaccesskey", "xamzsignature":
		return true
	}
	return false
}
