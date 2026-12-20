package reviewtest

import "dintal.io/harvest/fde/review"

type MockIdentityProvider struct {
	Reviewers []review.Reviewer
}

func NewMockIdentityProvider() *MockIdentityProvider {
	return &MockIdentityProvider{
		Reviewers: []review.Reviewer{
			{UserID: "reviewer-001", Name: "张三", SkillTags: []string{"recall-domain", "price-domain"}, Capacity: 50},
			{UserID: "reviewer-002", Name: "李四", SkillTags: []string{"recall-domain", "policy-domain"}, Capacity: 50},
			{UserID: "reviewer-003", Name: "王五", SkillTags: []string{"price-domain"}, Capacity: 30},
			{UserID: "architect-001", Name: "赵六", SkillTags: []string{"data-architect"}, Capacity: 20},
		},
	}
}

func (m *MockIdentityProvider) GetReviewers(skillTag string) ([]review.Reviewer, error) {
	var result []review.Reviewer
	for _, r := range m.Reviewers {
		for _, tag := range r.SkillTags {
			if tag == skillTag {
				result = append(result, r)
				break
			}
		}
	}
	return result, nil
}
