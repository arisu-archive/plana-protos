package protos

type PermanentMiniGameTableBoardMoveResponse struct {
	ResponsePacket
	PlayerDB     *TBGPlayerDB    `json:",omitempty,omitzero"`
	SaveDB       *TBGBoardSaveDB `json:",omitempty,omitzero"`
	EncounterDB  TBGEncounterDBPoly
	SessionPoint int64 `json:",omitempty,omitzero"`
}
