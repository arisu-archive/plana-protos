package protos

type PermanentMiniGameDefenseGetInfoResponse struct {
	ResponsePacket
	DefenseStageHistoryDBs []*MiniGameDefenseStageHistoryDB
	Score                  int64 `json:",omitempty,omitzero"`
	BestScore              int64 `json:",omitempty,omitzero"`
}
