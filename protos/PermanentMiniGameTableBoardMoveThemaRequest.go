package protos

type PermanentMiniGameTableBoardMoveThemaRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
