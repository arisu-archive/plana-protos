package protos

type PermanentMiniGameDreamMakerAttendScheduleRequest struct {
	RequestPacket
	EventContentId  int64 `json:",omitempty,omitzero"`
	ScheduleGroupId int64 `json:",omitempty,omitzero"`
}
