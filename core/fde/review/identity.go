package review

// IdentityProvider 身份服务接口 — 由宿主注入实现
type IdentityProvider interface {
	GetReviewers(skillTag string) ([]Reviewer, error)
}
