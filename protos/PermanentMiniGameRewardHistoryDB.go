package protos

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type PermanentMiniGameRewardHistoryDB struct {
	EventContentId   int64                     `json:",omitempty,omitzero"`
	EventContentType flatdata.EventContentType `json:",omitempty,omitzero"`
	ReceivedMaxTier  int32                     `json:",omitempty,omitzero"`
	UpdateDate       MxTime                    `json:",omitempty,omitzero"`
}
