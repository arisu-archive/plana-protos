package protos

type PermanentMiniGameScoreRewardReceiveResponse struct {
	ResponsePacket
	ParcelResultDB  *ParcelResultDB `json:",omitempty,omitzero"`
	ReceivedMaxTier int32           `json:",omitempty,omitzero"`
}
