package protos

type PermanentMiniGameTableBoardClearThemaRequest struct {
	RequestPacket
	EventContentId              int64 `json:",omitempty,omitzero"`
	PreserveItemEffectUniqueIds []int64
}
