package protos

type VoiceMailListResponse struct {
	ResponsePacket
	VoiceMailDBs []*VoiceMailDB
}
