package protos

type PermanentMiniGameTableBoardResurrectRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
