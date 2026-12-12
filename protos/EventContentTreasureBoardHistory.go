package protos

type EventContentTreasureBoardHistory struct {
	TreasureIds            []int64
	NormalCells            []*EventContentTreasureCell
	Treasures              []*EventContentTreasureObject
	CertainOpenChargeCount int32 `json:",omitempty,omitzero"`
	CertainOpenStackCount  int32 `json:",omitempty,omitzero"`
}
