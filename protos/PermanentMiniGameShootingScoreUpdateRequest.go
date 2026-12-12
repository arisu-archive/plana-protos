package protos

type PermanentMiniGameShootingScoreUpdateRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
	Score          int64 `json:",omitempty,omitzero"`
}
