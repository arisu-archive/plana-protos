package protos

type MiniGameRoadPuzzleSelectSkillRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
	UniqueId       int64 `json:",omitempty,omitzero"`
	Round          int64 `json:",omitempty,omitzero"`
	SkillUniqueId  int64 `json:",omitempty,omitzero"`
}
