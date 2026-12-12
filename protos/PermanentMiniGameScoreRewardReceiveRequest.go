package protos

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type PermanentMiniGameScoreRewardReceiveRequest struct {
	RequestPacket
	EventContentId   int64                     `json:",omitempty,omitzero"`
	EventContentType flatdata.EventContentType `json:",omitempty,omitzero"`
}
