package protos

type MiniGameRoadPuzzleSelectSkillResponse struct {
	ResponsePacket
	SaveDB *RoadPuzzleBoardSaveDB `json:",omitempty,omitzero"`
}
