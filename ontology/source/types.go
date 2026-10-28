package source

// Source 数据来源运行时配置
type Source struct {
	ID            string
	Name          string
	URL           string
	SourceType    string
	TrustLevel    string
	ConnectorType string
	TargetEntity  string
	HealthState   string
	State         string
}
