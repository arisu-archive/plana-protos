package protos

type PermanentMiniGameTableBoardClearThemaResponse struct {
	ResponsePacket
	SaveDB        *TBGBoardSaveDB `json:",omitempty,omitzero"`
	MapClearScore int64           `json:",omitempty,omitzero"`
}
