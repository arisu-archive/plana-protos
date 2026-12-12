package protos

type PermanentMiniGameDreamMakerEndingRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
