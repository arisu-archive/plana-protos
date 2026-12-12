package protos

type PermanentMiniGameDreamMakerNewGameResponse struct {
	ResponsePacket
	InfoDB       *MiniGameDreamMakerInfoDB `json:",omitempty,omitzero"`
	ParameterDBs []*MiniGameDreamMakerParameterDB
}
