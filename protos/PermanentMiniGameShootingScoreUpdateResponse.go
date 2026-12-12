package protos

type PermanentMiniGameShootingScoreUpdateResponse struct {
	ResponsePacket
	BestScore   int64 `json:",omitempty,omitzero"`
	IsNewRecord bool  `json:",omitempty,omitzero"`
}
