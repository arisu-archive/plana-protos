package protos

type AccountGetMigrationUrlResponse struct {
	ResponsePacket
	MigrationUrl string `json:",omitempty,omitzero"`
}
