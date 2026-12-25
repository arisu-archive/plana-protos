package protos

type CheatFlags int32

const (
	CheatFlags_None      CheatFlags = 0
	CheatFlags_Conquest  CheatFlags = 1
	CheatFlags_Mission   CheatFlags = 2
	CheatFlags_VoiceMail CheatFlags = 4
)
