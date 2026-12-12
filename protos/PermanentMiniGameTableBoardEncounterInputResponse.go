package protos

type PermanentMiniGameTableBoardEncounterInputResponse struct {
	ResponsePacket
	SaveDB                   *TBGBoardSaveDB `json:",omitempty,omitzero"`
	EncounterDB              TBGEncounterDBPoly
	PlayerDiceResult         []int32
	PlayerAddDotEffectResult *int32             `json:",omitempty,omitzero"`
	PlayerDicePlayResult     *TBGDiceRollResult `json:",omitempty,omitzero"`
	SessionPoint             int64              `json:",omitempty,omitzero"`
}
