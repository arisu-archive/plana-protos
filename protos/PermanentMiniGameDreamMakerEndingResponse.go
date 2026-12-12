package protos

type PermanentMiniGameDreamMakerEndingResponse struct {
	ResponsePacket
	InfoDB       *MiniGameDreamMakerInfoDB `json:",omitempty,omitzero"`
	ParameterDBs []*MiniGameDreamMakerParameterDB
	EndingDB     *MiniGameDreamMakerEndingDB `json:",omitempty,omitzero"`
	BestScore    int64                       `json:",omitempty,omitzero"`
}
