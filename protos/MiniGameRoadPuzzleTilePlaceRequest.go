package protos

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type MiniGameRoadPuzzleTilePlaceRequest struct {
	RequestPacket
	EventContentId  int64                        `json:",omitempty,omitzero"`
	UniqueId        int64                        `json:",omitempty,omitzero"`
	Round           int64                        `json:",omitempty,omitzero"`
	RailTileToPlace *RoadPuzzleRailTileData      `json:",omitempty,omitzero"`
	UsedSkillType   flatdata.RoadPuzzleSkillType `json:",omitempty,omitzero"`
}
