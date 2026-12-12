package protos

type PermanentMiniGameDreamMakerDailyClosingRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
