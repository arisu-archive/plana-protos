package protos

type VoiceMailReadRequest struct {
	RequestPacket
	VoiceMailId int64 `json:",omitempty,omitzero"`
}
