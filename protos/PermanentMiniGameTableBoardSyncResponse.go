package protos

type PermanentMiniGameTableBoardSyncResponse struct {
	ResponsePacket
	SaveDB    *TBGBoardSaveDB `json:",omitempty,omitzero"`
	BestScore int64           `json:",omitempty,omitzero"`
}
