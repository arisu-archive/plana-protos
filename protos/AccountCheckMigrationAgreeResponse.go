package protos

type AccountCheckMigrationAgreeResponse struct {
	ResponsePacket
	Status MigrationAgreeStatus `json:",omitempty,omitzero"`
}
