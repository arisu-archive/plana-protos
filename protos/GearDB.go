package protos

import (
	"encoding/json"
	"fmt"
)

type GearDB struct {
	ParcelBase
	ServerId               int64                  `json:",omitempty,omitzero"`
	UniqueId               int64                  `json:",omitempty,omitzero"`
	Level                  int32                  `json:",omitempty,omitzero"`
	Exp                    int64                  `json:",omitempty,omitzero"`
	Tier                   int32                  `json:",omitempty,omitzero"`
	SlotIndex              GearDBSlotIndexDefault `json:",omitzero"`
	BoundCharacterServerId int64                  `json:",omitempty,omitzero"`
}

type GearDBSlotIndexDefault int64

func (s GearDBSlotIndexDefault) IsZero() bool {
	return s == GearDBSlotIndexDefault(4)
}

func (x *GearDB) UnmarshalJSON(data []byte) error {
	type aliasGearDB GearDB
	v := aliasGearDB{
		SlotIndex: GearDBSlotIndexDefault(4),
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("unmarshal GearDB: %w", err)
	}
	*x = GearDB(v)
	return nil
}
