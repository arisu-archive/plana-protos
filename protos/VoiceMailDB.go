package protos

type VoiceMailDB struct {
	VoiceMailId int64   `json:",omitempty,omitzero"`
	ReceiveDate MxTime  `json:",omitempty,omitzero"`
	ReadDate    *MxTime `json:",omitempty,omitzero"`
}
