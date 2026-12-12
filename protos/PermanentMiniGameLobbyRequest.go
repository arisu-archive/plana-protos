package protos

type PermanentMiniGameLobbyRequest struct {
	RequestPacket
	EventContentGroupId int64 `json:",omitempty,omitzero"`
}
