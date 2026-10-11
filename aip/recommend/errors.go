package recommend

import "fmt"

// UnknownCapabilityError 表示 Recommend 调用了未注册的能力 id。
type UnknownCapabilityError struct {
	CapabilityID string
}

func (e *UnknownCapabilityError) Error() string {
	return fmt.Sprintf("recommend: unknown capability %q", e.CapabilityID)
}
