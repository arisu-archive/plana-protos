package protos

type MigrationAgreeStatus int32

const (
	MigrationAgreeStatus_Skipped   MigrationAgreeStatus = 0
	MigrationAgreeStatus_Agreed    MigrationAgreeStatus = 1
	MigrationAgreeStatus_NotAgreed MigrationAgreeStatus = 2
)
