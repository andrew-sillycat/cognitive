package modelpack

// Pack 模型包元信息
type Pack struct {
	ID      string
	Name    string
	Domain  string
	Version string
	Status  string // installed | disabled
}

// Discovery 模型包发现接口
type Discovery interface {
	List() ([]*Pack, error)
	Get(id string) (*Pack, error)
}
