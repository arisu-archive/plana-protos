package protos

type VoiceMailReadResponse struct {
	ResponsePacket
	VoiceMailDB    *VoiceMailDB    `json:",omitempty,omitzero"`
	ParcelResultDB *ParcelResultDB `json:",omitempty,omitzero"`
}
