package protos

type PermanentMiniGameDefenseBattleResultResponse struct {
	ResponsePacket
	StageHistoryDB *MiniGameDefenseStageHistoryDB `json:",omitempty,omitzero"`
	Score          int64                          `json:",omitempty,omitzero"`
	BestScore      int64                          `json:",omitempty,omitzero"`
	IsNewRecord    bool                           `json:",omitempty,omitzero"`
}
