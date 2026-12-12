package protos

type PermanentMiniGameDreamMakerDailyClosingResponse struct {
	ResponsePacket
	InfoDB       *MiniGameDreamMakerInfoDB `json:",omitempty,omitzero"`
	ParameterDBs []*MiniGameDreamMakerParameterDB
}
