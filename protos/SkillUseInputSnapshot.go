package protos

type SkillUseInputSnapshot struct {
	TargetEntityId    *EntityId `json:",omitempty,omitzero"`
	TargetCharacterId int64     `json:",omitempty,omitzero"`
	PositionX         float32   `json:",omitempty,omitzero"`
	PositionY         float32   `json:",omitempty,omitzero"`
	DirectionX        float32   `json:",omitempty,omitzero"`
	DirectionY        float32   `json:",omitempty,omitzero"`
	AutoTargeting     bool      `json:",omitempty,omitzero"`
	IsEmpty           bool      `json:",omitempty,omitzero"`
}
