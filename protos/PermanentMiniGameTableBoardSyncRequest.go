package protos

type PermanentMiniGameTableBoardSyncRequest struct {
	RequestPacket
	EventContentId int64 `json:",omitempty,omitzero"`
}
