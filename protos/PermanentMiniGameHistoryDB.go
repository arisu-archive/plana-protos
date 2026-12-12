package protos

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type PermanentMiniGameHistoryDB struct {
	EventContentId   int64                     `json:",omitempty,omitzero"`
	EventContentType flatdata.EventContentType `json:",omitempty,omitzero"`
	BestScore        int64                     `json:",omitempty,omitzero"`
	UpdateDate       MxTime                    `json:",omitempty,omitzero"`
}
