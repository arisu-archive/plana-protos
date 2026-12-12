package protos

type PermanentMiniGameDreamMakerAttendScheduleResponse struct {
	ResponsePacket
	InfoDB                    *MiniGameDreamMakerInfoDB `json:",omitempty,omitzero"`
	ParameterDBs              []*MiniGameDreamMakerParameterDB
	ScheduleResultId          int64 `json:",omitempty,omitzero"`
	EventContentCollectionDBs []*EventContentCollectionDB
}
