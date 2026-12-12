package protos

type MissionRetroactiveResponse struct {
	ResponsePacket
	DeferredMissionUniqueIds []int64
}
