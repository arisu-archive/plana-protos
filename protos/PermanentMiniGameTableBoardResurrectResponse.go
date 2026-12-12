package protos

type PermanentMiniGameTableBoardResurrectResponse struct {
	ResponsePacket
	PlayerDB     *TBGPlayerDB `json:",omitempty,omitzero"`
	SessionPoint int64        `json:",omitempty,omitzero"`
}
