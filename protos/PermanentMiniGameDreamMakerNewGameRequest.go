package protos

type PermanentMiniGameDreamMakerNewGameRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
