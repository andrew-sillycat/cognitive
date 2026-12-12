package registry

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
)

// ComputeEntityID 根据实体类型和身份字段计算稳定 ID
func ComputeEntityID(entityType string, identityFields map[string]any) string {
	keys := make([]string, 0, len(identityFields))
	for k := range identityFields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := md5.New()
	h.Write([]byte(entityType))
	for _, k := range keys {
		h.Write([]byte(k))
		v, _ := json.Marshal(identityFields[k])
		h.Write(v)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// ComputeContentHash 根据属性计算内容哈希（用于去重）
func ComputeContentHash(props map[string]any) string {
	data, _ := json.Marshal(props)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
