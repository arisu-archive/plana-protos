package protos

type PermanentMiniGameDreamMakerGetInfoResponse struct {
	ResponsePacket
	InfoDB                    *MiniGameDreamMakerInfoDB `json:",omitempty,omitzero"`
	ParameterDBs              []*MiniGameDreamMakerParameterDB
	EndingDBs                 []*MiniGameDreamMakerEndingDB
	EventContentCollectionDBs []*EventContentCollectionDB
	BestScore                 int64 `json:",omitempty,omitzero"`
}
