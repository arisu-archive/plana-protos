package protos

type PermanentMiniGameDreamMakerRestartRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
