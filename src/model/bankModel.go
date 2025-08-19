package model

type Bank struct {
	NamaBank   string `bson:"nama_bank" json:"nama_bank"`
	NoRekening string `bson:"no_rekening" json:"no_rekening"`
}
