package protos

type PermanentMiniGameTableBoardSettleResponse struct {
	ResponsePacket
	Score       int64 `json:",omitempty,omitzero"`
	BestScore   int64 `json:",omitempty,omitzero"`
	IsNewRecord bool  `json:",omitempty,omitzero"`
}
