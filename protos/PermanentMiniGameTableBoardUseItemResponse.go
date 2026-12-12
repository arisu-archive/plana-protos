package protos

type PermanentMiniGameTableBoardUseItemResponse struct {
	ResponsePacket
	PlayerDB *TBGPlayerDB `json:",omitempty,omitzero"`
}
