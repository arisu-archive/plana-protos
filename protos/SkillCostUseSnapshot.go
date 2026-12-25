package protos

type SkillCostUseSnapshot struct {
	Frame              int64                    `json:",omitempty,omitzero"`
	Used               float32                  `json:",omitempty,omitzero"`
	CharId             int64                    `json:",omitempty,omitzero"`
	Level              int32                    `json:",omitempty,omitzero"`
	SkillGroupId       string                   `json:",omitempty,omitzero"`
	Inputs             []*SkillUseInputSnapshot `json:",omitempty"`
	SelectedSkillIndex int32                    `json:",omitempty,omitzero"`
	OwnerEntityId      *EntityId                `json:",omitempty,omitzero"`
	CastOwnerEntityId  *EntityId                `json:",omitempty,omitzero"`
}
