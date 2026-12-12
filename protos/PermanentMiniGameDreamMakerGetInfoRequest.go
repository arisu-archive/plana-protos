package protos

type PermanentMiniGameDreamMakerGetInfoRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
