package protos

type TacticalRelayEndBattleRequest struct {
	RequestPacket
	SeasonId int64          `json:",omitempty,omitzero"`
	StageId  int64          `json:",omitempty,omitzero"`
	Summary  *BattleSummary `json:",omitempty,omitzero"`
}
