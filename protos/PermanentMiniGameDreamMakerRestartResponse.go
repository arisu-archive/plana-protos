package protos

type PermanentMiniGameDreamMakerRestartResponse struct {
	ResponsePacket
	InfoDB       *MiniGameDreamMakerInfoDB `json:",omitempty,omitzero"`
	ParameterDBs []*MiniGameDreamMakerParameterDB
}
