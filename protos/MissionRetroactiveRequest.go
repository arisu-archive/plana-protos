package protos

type MissionRetroactiveRequest struct {
	RequestPacket
	MissionUniqueIds []int64
}
