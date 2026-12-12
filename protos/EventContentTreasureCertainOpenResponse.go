package protos

type EventContentTreasureCertainOpenResponse struct {
	ResponsePacket
	BoardHistoryDB *EventContentTreasureHistoryDB `json:",omitempty,omitzero"`
	ParcelResultDB *ParcelResultDB                `json:",omitempty,omitzero"`
	OpenedCell     *EventContentTreasureCell      `json:",omitempty,omitzero"`
}
