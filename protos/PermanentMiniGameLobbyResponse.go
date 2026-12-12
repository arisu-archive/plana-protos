package protos

type PermanentMiniGameLobbyResponse struct {
	ResponsePacket
	HistoryDBs       []*PermanentMiniGameHistoryDB
	RewardHistoryDBs []*PermanentMiniGameRewardHistoryDB
}
