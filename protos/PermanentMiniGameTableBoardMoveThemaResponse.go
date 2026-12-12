package protos

type PermanentMiniGameTableBoardMoveThemaResponse struct {
	ResponsePacket
	SaveDB        *TBGBoardSaveDB `json:",omitempty,omitzero"`
	MapClearScore int64           `json:",omitempty,omitzero"`
}
