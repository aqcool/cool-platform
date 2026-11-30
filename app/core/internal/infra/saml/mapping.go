package saml

import (
	"encoding/json"
	"fmt"

	"github.com/crewjam/saml"
)

// AttributeMapping 属性映射配置
type AttributeMapping struct {
	Email       string `json:"email"`       // 邮箱属性名
	Name        string `json:"name"`        // 用户名属性名
	FirstName   string `json:"firstName"`   // 姓名属性名
	LastName    string `json:"lastName"`    // 姓名属性名
	DisplayName string `json:"displayName"` // 显示名称属性名
	Phone       string `json:"phone"`       // 手机号属性名
	Department  string `json:"department"`  // 部门属性名
	Title       string `json:"title"`       // 职位属性名
}

// DefaultAttributeMapping 默认属性映射
var DefaultAttributeMapping = AttributeMapping{
	Email:       "email",
	Name:        "name",
	FirstName:   "firstName",
	LastName:    "lastName",
	DisplayName: "displayName",
	Phone:       "phone",
	Department:  "department",
	Title:       "title",
}

// UserAttributes 用户属性（映射后的）
type UserAttributes struct {
	Email       string
	Name        string
	FirstName   string
	LastName    string
	DisplayName string
	Phone       string
	Department  string
	Title       string
	Extra       map[string]string // 额外属性
}

// ParseAttributeMapping 解析属性映射配置
func ParseAttributeMapping(mappingJSON string) (*AttributeMapping, error) {
	if mappingJSON == "" {
		return &DefaultAttributeMapping, nil
	}

	mapping := &AttributeMapping{}
	if err := json.Unmarshal([]byte(mappingJSON), mapping); err != nil {
		return nil, fmt.Errorf("parse attribute mapping failed: %w", err)
	}

	return mapping, nil
}

// MapAttributes 映射 SAML 属性到用户属性
func MapAttributes(assertion *saml.Assertion, mapping *AttributeMapping) (*UserAttributes, error) {
	attributes := &UserAttributes{
		Extra: make(map[string]string),
	}

	// 构建属性映射表
	attrMap := make(map[string][]string)
	for _, statement := range assertion.AttributeStatements {
		for _, attr := range statement.Attributes {
			values := make([]string, 0, len(attr.Values))
			for _, value := range attr.Values {
				values = append(values, value.Value)
			}
			attrMap[attr.Name] = values
		}
	}

	// 映射标准属性
	if mapping.Email != "" && len(attrMap[mapping.Email]) > 0 {
		attributes.Email = attrMap[mapping.Email][0]
	}

	if mapping.Name != "" && len(attrMap[mapping.Name]) > 0 {
		attributes.Name = attrMap[mapping.Name][0]
	}

	if mapping.FirstName != "" && len(attrMap[mapping.FirstName]) > 0 {
		attributes.FirstName = attrMap[mapping.FirstName][0]
	}

	if mapping.LastName != "" && len(attrMap[mapping.LastName]) > 0 {
		attributes.LastName = attrMap[mapping.LastName][0]
	}

	if mapping.DisplayName != "" && len(attrMap[mapping.DisplayName]) > 0 {
		attributes.DisplayName = attrMap[mapping.DisplayName][0]
	}

	if mapping.Phone != "" && len(attrMap[mapping.Phone]) > 0 {
		attributes.Phone = attrMap[mapping.Phone][0]
	}

	if mapping.Department != "" && len(attrMap[mapping.Department]) > 0 {
		attributes.Department = attrMap[mapping.Department][0]
	}

	if mapping.Title != "" && len(attrMap[mapping.Title]) > 0 {
		attributes.Title = attrMap[mapping.Title][0]
	}

	// 收集额外属性（排除已映射的）
	mappedAttrs := map[string]bool{
		mapping.Email:       true,
		mapping.Name:        true,
		mapping.FirstName:   true,
		mapping.LastName:    true,
		mapping.DisplayName: true,
		mapping.Phone:       true,
		mapping.Department:  true,
		mapping.Title:       true,
	}

	for name, values := range attrMap {
		if !mappedAttrs[name] && len(values) > 0 {
			attributes.Extra[name] = values[0]
		}
	}

	return attributes, nil
}

// ExtractNameID 提取 NameID
func ExtractNameID(assertion *saml.Assertion) string {
	if assertion.Subject != nil && assertion.Subject.NameID != nil {
		return assertion.Subject.NameID.Value
	}
	return ""
}

// ExtractSessionIndex 提取 SessionIndex
func ExtractSessionIndex(assertion *saml.Assertion) string {
	for _, statement := range assertion.AuthnStatements {
		if statement.SessionIndex != "" {
			return statement.SessionIndex
		}
	}
	return ""
}

// SerializeAttributes 序列化属性为 JSON
func SerializeAttributes(assertion *saml.Assertion) (string, error) {
	attrs := make(map[string][]string)
	for _, statement := range assertion.AttributeStatements {
		for _, attr := range statement.Attributes {
			values := make([]string, 0, len(attr.Values))
			for _, value := range attr.Values {
				values = append(values, value.Value)
			}
			attrs[attr.Name] = values
		}
	}

	data, err := json.Marshal(attrs)
	if err != nil {
		return "", fmt.Errorf("serialize attributes failed: %w", err)
	}

	return string(data), nil
}