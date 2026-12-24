package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// 内置国标与通用领域标量常量（与 verification_metamodel.go 中的金融标量共同组成 ≤15 个冻结白名单）。
const (
	ValueTypeCreditCode = "credit_code" // GB:32100-2015 18位统一社会信用代码（含 MOD 31 校验位）
	ValueTypeIDCard     = "id_card"     // GB:11643-1999 18位公民身份号码（含生日校验 + MOD 11-2 校验位）
	ValueTypePhone      = "phone"       // 中国大陆 11 位手机号或 E.164 国际号码
	ValueTypeEmail      = "email"       // 标准电子邮箱
)

// ErrValueTypeRetired 标识输入携带了已下线的独立 ValueType 绑定字段。
var ErrValueTypeRetired = errors.New("独立值类型（value_type_ref / value_type_version）已下线，请改用内置标量 type、内联 validation 与 term_ref")

// TypeKind 封闭类型构造器分类（A⁺ 定稿 ADT）。
type TypeKind string

const (
	TypeKindScalar    TypeKind = "scalar"
	TypeKindStruct    TypeKind = "struct"
	TypeKindList      TypeKind = "list"
	TypeKindEntityRef TypeKind = "entity_ref"
)

// TypeRef 封闭和类型（Scalar | Struct | List | EntityRef）。
type TypeRef struct {
	Kind TypeKind `json:"kind"`
	Name string   `json:"name,omitempty"`
	Elem *TypeRef `json:"elem,omitempty"`
}

// ResolvePropertyTypeRef 将属性 / 结构体子字段 / 接口共享属性的 (type, struct_ref) 解析为封闭 TypeRef。
// 任何非法组合（如标量携带 struct_ref、struct 缺失 struct_ref、实体属性使用 object_ref）直接返回错误。
func ResolvePropertyTypeRef(typeName, structRef string) (TypeRef, error) {
	t := strings.TrimSpace(typeName)
	sr := strings.TrimSpace(structRef)
	if t == "" {
		return TypeRef{}, fmt.Errorf("type is required")
	}
	if !ValidPropertyType(t) {
		return TypeRef{}, fmt.Errorf("unsupported property type %q", t)
	}
	switch t {
	case ValueTypeStruct:
		if sr == "" {
			return TypeRef{}, fmt.Errorf("struct_ref is required when type is struct")
		}
		return TypeRef{Kind: TypeKindStruct, Name: sr}, nil
	case ValueTypeStructArray:
		if sr == "" {
			return TypeRef{}, fmt.Errorf("struct_ref is required when type is struct[]")
		}
		elem := TypeRef{Kind: TypeKindStruct, Name: sr}
		return TypeRef{Kind: TypeKindList, Elem: &elem}, nil
	}
	if sr != "" {
		return TypeRef{}, fmt.Errorf("struct_ref %q is only valid when type is struct or struct[], got %q", sr, t)
	}
	if strings.HasSuffix(t, "[]") {
		base := strings.TrimSuffix(t, "[]")
		elem := TypeRef{Kind: TypeKindScalar, Name: base}
		return TypeRef{Kind: TypeKindList, Elem: &elem}, nil
	}
	if t == "array" || t == "list" {
		return TypeRef{Kind: TypeKindList}, nil
	}
	return TypeRef{Kind: TypeKindScalar, Name: t}, nil
}

// ValidFunctionPortScalarType 判断类型名是否为函数端口可直接使用的标量类型。
func ValidFunctionPortScalarType(typeName string) bool {
	switch strings.TrimSpace(typeName) {
	case "string", "text", "enum",
		"integer", "int", "int64", "long",
		"float", "double", "number",
		ValueTypeDecimal, ValueTypeMoneyFen, ValueTypeRateBps,
		ValueTypeCreditCode, ValueTypeIDCard, ValueTypePhone, ValueTypeEmail,
		"boolean", "bool",
		"date", "datetime", "timestamp":
		return true
	default:
		return false
	}
}

// ResolveFunctionPortTypeRef 将函数端口契约解析为封闭 TypeRef（支持 Scalar 与 EntityRef）。
func ResolveFunctionPortTypeRef(p FunctionPort) (TypeRef, error) {
	if p.HasRetiredValueType() {
		return TypeRef{}, ErrValueTypeRetired
	}
	kind := strings.TrimSpace(p.Kind)
	if kind == "" {
		kind = "value"
	}
	if kind != "value" {
		if kind != "object_ref" && kind != "object_set" && kind != "object_snapshot" {
			return TypeRef{}, fmt.Errorf("unsupported function port kind %q", kind)
		}
		obj := strings.TrimSpace(p.ObjectTypeRef)
		if obj == "" {
			return TypeRef{}, fmt.Errorf("object_type_ref is required when port kind is %q", kind)
		}
		if t := strings.TrimSpace(p.Type); t != "" && t != kind && ValidFunctionPortScalarType(t) {
			return TypeRef{}, fmt.Errorf("entity port %q cannot simultaneously declare scalar type %q", p.Name, t)
		}
		return TypeRef{Kind: TypeKindEntityRef, Name: obj}, nil
	}
	if strings.TrimSpace(p.ObjectTypeRef) != "" {
		return TypeRef{}, fmt.Errorf("value port %q cannot declare object_type_ref", p.Name)
	}
	t := strings.TrimSpace(p.Type)
	if !ValidFunctionPortScalarType(t) {
		return TypeRef{}, fmt.Errorf("value port %q must declare a valid scalar type, got %q", p.Name, p.Type)
	}
	return TypeRef{Kind: TypeKindScalar, Name: t}, nil
}

// --- 内置领域标量冻结校验算法（护栏二 & 三） ---

const usccAlphabet = "0123456789ABCDEFGHJKLMNPQRTUWXY"

var (
	usccWeights  = [17]int{1, 3, 9, 27, 19, 26, 16, 17, 20, 29, 25, 13, 8, 24, 10, 30, 28}
	idWeights    = [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	idCheckChars = [11]byte{'1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'}
	phoneRegex   = regexp.MustCompile(`^(?:1[3-9]\d{9}|\+[1-9]\d{6,14})$`)
	emailRegex   = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,63}$`)
	intLiteralRe = regexp.MustCompile(`^-?\d+$`)
)

// ValidateCreditCode 严格按 GB 32100-2015 校验 18 位统一社会信用代码（字符集排除 I/O/Z/S/V + MOD 31 校验位）。
func ValidateCreditCode(code string) error {
	if len(code) != 18 {
		return fmt.Errorf("credit_code must be 18 characters")
	}
	sum := 0
	for i := 0; i < 17; i++ {
		idx := strings.IndexByte(usccAlphabet, code[i])
		if idx < 0 {
			return fmt.Errorf("credit_code contains illegal character %q at index %d", code[i], i)
		}
		sum += idx * usccWeights[i]
	}
	lastIdx := strings.IndexByte(usccAlphabet, code[17])
	if lastIdx < 0 {
		return fmt.Errorf("credit_code contains illegal check character %q", code[17])
	}
	expectedIdx := (31 - (sum % 31)) % 31
	if lastIdx != expectedIdx {
		return fmt.Errorf("credit_code MOD-31 checksum mismatch")
	}
	return nil
}

// ValidateIDCard 严格按 GB 11643-1999 校验 18 位公民身份号码（大写 X、真实公历出生日期 + ISO 7064 MOD 11-2 校验码）。
func ValidateIDCard(id string) error {
	if len(id) != 18 {
		return fmt.Errorf("id_card must be 18 characters")
	}
	sum := 0
	for i := 0; i < 17; i++ {
		ch := id[i]
		if ch < '0' || ch > '9' {
			return fmt.Errorf("id_card position %d must be digit", i)
		}
		sum += int(ch-'0') * idWeights[i]
	}
	last := id[17]
	if !((last >= '0' && last <= '9') || last == 'X') {
		return fmt.Errorf("id_card check character must be 0-9 or uppercase X")
	}
	dobStr := id[6:14]
	dob, err := time.Parse("20060102", dobStr)
	if err != nil || dob.Format("20060102") != dobStr || dob.Year() < 1900 || dob.Year() > 2100 {
		return fmt.Errorf("id_card contains invalid birth date %q", dobStr)
	}
	expected := idCheckChars[sum%11]
	if last != expected {
		return fmt.Errorf("id_card MOD 11-2 checksum mismatch")
	}
	return nil
}

// ValidateValidationDef 校验内联 ValidationDef 自身的静态合法性（如正则可编译、min <= max）。
func ValidateValidationDef(v *ValidationDef) error {
	if v == nil {
		return nil
	}
	if v.Min != nil && v.Max != nil && *v.Min > *v.Max {
		return fmt.Errorf("validation min (%v) cannot exceed max (%v)", *v.Min, *v.Max)
	}
	if v.Pattern != "" {
		if _, err := regexp.Compile(v.Pattern); err != nil {
			return fmt.Errorf("invalid validation pattern %q: %w", v.Pattern, err)
		}
	}
	return nil
}

// ValidateScalarValue 执行「内置标量固有校验 ∧ 内联 ValidationDef」交集边界断言。
// 内联 ValidationDef 只能收窄约束，绝不能放宽内置标量底线。
func ValidateScalarValue(typeName string, val any, validation *ValidationDef) error {
	if val == nil {
		return fmt.Errorf("value is required")
	}
	t := strings.TrimSpace(typeName)

	var (
		hasNum   bool
		intValue *int64
		numF     float64
		hasStr   bool
		strV     string
	)

	switch t {
	case ValueTypeMoneyFen, ValueTypeRateBps, "integer", "int", "int64", "long":
		iv, err := parseStrictInt64(val)
		if err != nil {
			return fmt.Errorf("%s expects int64 integer: %w", t, err)
		}
		hasNum, intValue = true, &iv
	case ValueTypeDecimal, "float", "double", "number":
		fv, err := parseStrictNumber(val)
		if err != nil {
			return fmt.Errorf("%s expects finite number: %w", t, err)
		}
		hasNum, numF = true, fv
	case "boolean", "bool":
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("%s expects boolean", t)
		}
	case "date":
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("date expects YYYY-MM-DD string")
		}
		dt, err := time.Parse("2006-01-02", s)
		if err != nil || dt.Format("2006-01-02") != s {
			return fmt.Errorf("invalid date %q (expected YYYY-MM-DD)", s)
		}
		hasStr, strV = true, s
	case "datetime", "timestamp":
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("%s expects RFC3339 timestamp string", t)
		}
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			if _, errNano := time.Parse(time.RFC3339Nano, s); errNano != nil {
				return fmt.Errorf("invalid %s %q (expected RFC3339)", t, s)
			}
		}
		hasStr, strV = true, s
	case ValueTypeCreditCode:
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("credit_code expects string")
		}
		if err := ValidateCreditCode(s); err != nil {
			return err
		}
		hasStr, strV = true, s
	case ValueTypeIDCard:
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("id_card expects string")
		}
		if err := ValidateIDCard(s); err != nil {
			return err
		}
		hasStr, strV = true, s
	case ValueTypePhone:
		s, ok := val.(string)
		if !ok || !phoneRegex.MatchString(s) {
			return fmt.Errorf("invalid phone format")
		}
		hasStr, strV = true, s
	case ValueTypeEmail:
		s, ok := val.(string)
		if !ok || len(s) > 254 || !emailRegex.MatchString(s) {
			return fmt.Errorf("invalid email format")
		}
		hasStr, strV = true, s
	case "string", "text", "enum":
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("%s expects string", t)
		}
		hasStr, strV = true, s
	default:
		return fmt.Errorf("unsupported scalar type %q", t)
	}

	if validation == nil {
		return nil
	}
	within := func(bound float64, minimum bool) bool {
		if !hasNum || math.IsInf(bound, 0) || math.IsNaN(bound) {
			return false
		}
		if intValue != nil {
			// Compare the schema bound with the original integer, even beyond 2^53.
			c := big.NewRat(*intValue, 1).Cmp(new(big.Rat).SetFloat64(bound))
			return minimum && c >= 0 || !minimum && c <= 0
		}
		return minimum && numF >= bound || !minimum && numF <= bound
	}
	if validation.Min != nil {
		if !within(*validation.Min, true) {
			return fmt.Errorf("value violates minimum constraint %v", *validation.Min)
		}
	}
	if validation.Max != nil {
		if !within(*validation.Max, false) {
			return fmt.Errorf("value violates maximum constraint %v", *validation.Max)
		}
	}
	if validation.Pattern != "" {
		if !hasStr {
			return fmt.Errorf("pattern constraint is not satisfied by non-string %s", t)
		}
		re, err := regexp.Compile(validation.Pattern)
		if err != nil {
			return fmt.Errorf("invalid pattern %q: %w", validation.Pattern, err)
		}
		if !re.MatchString(strV) {
			return fmt.Errorf("value does not match pattern %q", validation.Pattern)
		}
	}
	if len(validation.Enum) > 0 {
		matched := false
		if hasStr {
			matched = slices.Contains(validation.Enum, strV)
		} else {
			raw := fmt.Sprint(val)
			matched = slices.Contains(validation.Enum, raw)
		}
		if !matched {
			return fmt.Errorf("value is not in allowed enum %v", validation.Enum)
		}
	}
	return nil
}

func parseStrictInt64(val any) (int64, error) {
	switch n := val.(type) {
	case int:
		return int64(n), nil
	case int8:
		return int64(n), nil
	case int16:
		return int64(n), nil
	case int32:
		return int64(n), nil
	case int64:
		return n, nil
	case uint:
		if uint64(n) > math.MaxInt64 {
			return 0, fmt.Errorf("uint overflow")
		}
		return int64(n), nil
	case uint8:
		return int64(n), nil
	case uint16:
		return int64(n), nil
	case uint32:
		return int64(n), nil
	case uint64:
		if n > math.MaxInt64 {
			return 0, fmt.Errorf("uint64 overflow")
		}
		return int64(n), nil
	case json.Number:
		raw := string(n)
		if !intLiteralRe.MatchString(raw) {
			return 0, fmt.Errorf("must be exact integer literal, got %q", raw)
		}
		iv, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("int64 out of range %q: %w", raw, err)
		}
		return iv, nil
	case float64:
		const maxSafeFloatInt = 9007199254740991 // 2^53 - 1
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n || n > maxSafeFloatInt || n < -maxSafeFloatInt {
			return 0, fmt.Errorf("non-integer or precision-unsafe float64 %v", n)
		}
		return int64(n), nil
	default:
		return 0, fmt.Errorf("unexpected type %T", val)
	}
}

func parseStrictNumber(val any) (float64, error) {
	switch n := val.(type) {
	case int:
		return float64(n), nil
	case int8:
		return float64(n), nil
	case int16:
		return float64(n), nil
	case int32:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case uint:
		return float64(n), nil
	case uint8:
		return float64(n), nil
	case uint16:
		return float64(n), nil
	case uint32:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, fmt.Errorf("non-finite float32")
		}
		return f, nil
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, fmt.Errorf("non-finite float64")
		}
		return n, nil
	case json.Number:
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, fmt.Errorf("invalid numeric literal %q", string(n))
		}
		return f, nil
	default:
		return 0, fmt.Errorf("unexpected type %T", val)
	}
}

// --- 目标同构映射契约（TargetBindings）与封闭白名单 normalizer ---

var allowedNormalizers = map[string]struct{}{
	"trim":            {},
	"upper":           {},
	"lower":           {},
	"yuan_to_fen":     {},
	"wan_to_fen":      {},
	"parse_cn_amount": {},
	"parse_cny_upper": {},
	"pct_to_bps":      {},
	"yyyymmdd":        {},
	"iso_date":        {},
}

// ValidNormalizer 校验映射规范化算子是否在平台封闭白名单内。
func ValidNormalizer(name string) bool {
	if name == "" {
		return true
	}
	_, ok := allowedNormalizers[name]
	return ok
}

// FieldBindingDef 按目标属性形状同构的数据源绑定节点。
// 支持 YAML/JSON 单字符串简写（如 `customer_name: cust_col`）或完整结构（含 normalizer / dict_ref / default / fields）。
type FieldBindingDef struct {
	Column     string                     `yaml:"column,omitempty" json:"column,omitempty"`
	Normalizer string                     `yaml:"normalizer,omitempty" json:"normalizer,omitempty"`
	DictRef    string                     `yaml:"dict_ref,omitempty" json:"dict_ref,omitempty"`
	Default    any                        `yaml:"default,omitempty" json:"default,omitempty"`
	Fields     map[string]FieldBindingDef `yaml:"fields,omitempty" json:"fields,omitempty"`
}

func (b *FieldBindingDef) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		if node.Tag == "!!null" {
			return nil
		}
		b.Column = strings.TrimSpace(node.Value)
		return nil
	}
	type rawFieldBinding FieldBindingDef
	var raw rawFieldBinding
	if err := node.Decode(&raw); err != nil {
		return err
	}
	*b = FieldBindingDef(raw)
	return nil
}

func (b *FieldBindingDef) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var col string
		if err := json.Unmarshal(trimmed, &col); err != nil {
			return err
		}
		b.Column = strings.TrimSpace(col)
		return nil
	}
	type rawFieldBinding FieldBindingDef
	var raw rawFieldBinding
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	*b = FieldBindingDef(raw)
	return nil
}

// --- 退役字段显式检测辅助（确保空串或 null 的 value_type_ref 同样被编译期拒绝） ---

func yamlNodeHasRetiredValueTypeKey(node *yaml.Node) bool {
	if node == nil || node.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		switch node.Content[i].Value {
		case "value_type_ref", "value_type_version":
			return true
		}
	}
	return false
}

func jsonBytesHasRetiredValueTypeKey(data []byte) bool {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return false
	}
	_, hasRef := raw["value_type_ref"]
	_, hasVer := raw["value_type_version"]
	return hasRef || hasVer
}
