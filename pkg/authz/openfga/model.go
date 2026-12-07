package openfga

import (
	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
)

const (
	modelSchemaVersion = "1.1"
	expectedTypeCount  = 6
)

func directUserset() openfga.Userset {
	return openfga.Userset{This: &map[string]any{}}
}

func computedUserset(relation string) openfga.Userset {
	return openfga.Userset{
		ComputedUserset: &openfga.ObjectRelation{
			Object:   openfga.PtrString(""),
			Relation: openfga.PtrString(relation),
		},
	}
}

func tupleToUserset(tuplesetRelation, computedRelation string) openfga.Userset {
	return openfga.Userset{
		TupleToUserset: &openfga.TupleToUserset{
			Tupleset: openfga.ObjectRelation{
				Relation: openfga.PtrString(tuplesetRelation),
			},
			ComputedUserset: openfga.ObjectRelation{
				Relation: openfga.PtrString(computedRelation),
			},
		},
	}
}

func unionUsersets(children ...openfga.Userset) openfga.Userset {
	return openfga.Userset{
		Union: &openfga.Usersets{
			Child: children,
		},
	}
}

func relRef(typ string) openfga.RelationReference {
	return openfga.RelationReference{Type: typ}
}

func relRefSubject(typ, relation string) openfga.RelationReference {
	return openfga.RelationReference{
		Type:     typ,
		Relation: openfga.PtrString(relation),
	}
}

func relRefCondition(typ, condition string) openfga.RelationReference {
	return openfga.RelationReference{
		Type:      typ,
		Condition: openfga.PtrString(condition),
	}
}

func relRefSubjectCondition(typ, relation, condition string) openfga.RelationReference {
	return openfga.RelationReference{
		Type:      typ,
		Relation:  openfga.PtrString(relation),
		Condition: openfga.PtrString(condition),
	}
}

// AuthorizationModelRequest 构建 Cool-Platform 的全局 OpenFGA Schema 1.1 授权模型。
//
// 关系语义约定：
// - group.child: (group:sub, child, group:parent) -> 父用户组 member_or_sub 汇总所有子用户组成员
// - role.included_by: (role:composite, included_by, role:included) -> 分配复合角色时自动汇总其包含角色权限
func AuthorizationModelRequest() client.ClientWriteAuthorizationModelRequest {
	conditions := map[string]openfga.Condition{
		ConditionTimeWindow: {
			Name: ConditionTimeWindow,
			Expression: `(valid_from == timestamp("1970-01-01T00:00:00Z") || current_time >= valid_from) && ` +
				`(valid_until == timestamp("1970-01-01T00:00:00Z") || current_time <= valid_until)`,
			Parameters: &map[string]openfga.ConditionParamTypeRef{
				"current_time": {TypeName: openfga.TYPENAME_TIMESTAMP},
				"valid_from":   {TypeName: openfga.TYPENAME_TIMESTAMP},
				"valid_until":  {TypeName: openfga.TYPENAME_TIMESTAMP},
			},
		},
	}

	return client.ClientWriteAuthorizationModelRequest{
		SchemaVersion: modelSchemaVersion,
		TypeDefinitions: []openfga.TypeDefinition{
			{
				Type:      "user",
				Relations: &map[string]openfga.Userset{},
			},
			{
				Type: "tenant",
				Relations: &map[string]openfga.Userset{
					"super_admin": directUserset(),
					"admin":       unionUsersets(directUserset(), computedUserset("super_admin")),
					"member":      unionUsersets(directUserset(), computedUserset("admin")),
				},
				Metadata: &openfga.Metadata{
					Relations: &map[string]openfga.RelationMetadata{
						"super_admin": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("user")}},
						"admin":       {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("user")}},
						"member":      {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("user")}},
					},
				},
			},
			{
				Type: "group",
				Relations: &map[string]openfga.Userset{
					"tenant":        directUserset(),
					"child":         directUserset(),
					"member":        directUserset(),
					"member_or_sub": unionUsersets(computedUserset("member"), tupleToUserset("child", "member_or_sub")),
				},
				Metadata: &openfga.Metadata{
					Relations: &map[string]openfga.RelationMetadata{
						"tenant": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("tenant")}},
						"child":  {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("group")}},
						"member": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("user")}},
					},
				},
			},
			{
				Type: "application",
				Relations: &map[string]openfga.Userset{
					"tenant":          directUserset(),
					"allowed_subject": directUserset(),
					"can_access":      unionUsersets(computedUserset("allowed_subject"), tupleToUserset("tenant", "admin")),
					"app_admin":       unionUsersets(directUserset(), tupleToUserset("tenant", "admin")),
				},
				Metadata: &openfga.Metadata{
					Relations: &map[string]openfga.RelationMetadata{
						"tenant": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("tenant")}},
						"allowed_subject": {
							DirectlyRelatedUserTypes: &[]openfga.RelationReference{
								relRefSubject("tenant", "member"),
								relRef("user"),
								relRefSubject("group", "member_or_sub"),
								relRefSubject("role", "assignee"),
							},
						},
						"app_admin": {
							DirectlyRelatedUserTypes: &[]openfga.RelationReference{
								relRef("user"),
								relRefSubject("role", "assignee"),
							},
						},
					},
				},
			},
			{
				Type: "role",
				Relations: &map[string]openfga.Userset{
					"tenant":          directUserset(),
					"application":     directUserset(),
					"included_by":     directUserset(),
					"direct_assignee": directUserset(),
					"assignee":        unionUsersets(computedUserset("direct_assignee"), tupleToUserset("included_by", "assignee")),
				},
				Metadata: &openfga.Metadata{
					Relations: &map[string]openfga.RelationMetadata{
						"tenant":      {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("tenant")}},
						"application": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("application")}},
						"included_by": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("role")}},
						"direct_assignee": {
							DirectlyRelatedUserTypes: &[]openfga.RelationReference{
								relRef("user"),
								relRefCondition("user", ConditionTimeWindow),
								relRefSubject("group", "member_or_sub"),
								relRefSubjectCondition("group", "member_or_sub", ConditionTimeWindow),
							},
						},
					},
				},
			},
			{
				Type: "permission",
				Relations: &map[string]openfga.Userset{
					"tenant":      directUserset(),
					"application": directUserset(),
					"grantee":     directUserset(),
					"execute":     unionUsersets(computedUserset("grantee"), tupleToUserset("tenant", "super_admin")),
				},
				Metadata: &openfga.Metadata{
					Relations: &map[string]openfga.RelationMetadata{
						"tenant":      {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("tenant")}},
						"application": {DirectlyRelatedUserTypes: &[]openfga.RelationReference{relRef("application")}},
						"grantee": {
							DirectlyRelatedUserTypes: &[]openfga.RelationReference{
								relRefSubject("role", "assignee"),
								relRef("user"),
								relRef("application"),
							},
						},
					},
				},
			},
		},
		Conditions: &conditions,
	}
}
