package protos

type PermanentMiniGameTableBoardMoveRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
	Steps          []*HexLocation
}
